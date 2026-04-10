package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	"example.com/taskservice/internal/pkg/dateutil"
)

type ScheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{pool: pool}
}

func (r *ScheduleRepository) Create(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	const query = `
		INSERT INTO task_schedules (
			title,
			description,
			recurrence_type,
			starts_on,
			every_n_days,
			day_of_month,
			specific_dates,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, title, description, recurrence_type, starts_on, every_n_days, day_of_month, specific_dates, created_at, updated_at
	`

	specificDates, err := marshalSpecificDates(schedule.Recurrence.SpecificDates)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		schedule.Title,
		schedule.Description,
		schedule.Recurrence.Type,
		nullableDate(schedule.Recurrence.StartsOn),
		nullableInt(schedule.Recurrence.EveryNDays),
		nullableInt(schedule.Recurrence.DayOfMonth),
		specificDates,
		schedule.CreatedAt,
		schedule.UpdatedAt,
	)

	return scanSchedule(row)
}

func (r *ScheduleRepository) GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, recurrence_type, starts_on, every_n_days, day_of_month, specific_dates, created_at, updated_at
		FROM task_schedules
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	schedule, err := scanSchedule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduledomain.ErrNotFound
		}

		return nil, err
	}

	return schedule, nil
}

func (r *ScheduleRepository) Update(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	const query = `
		UPDATE task_schedules
		SET title = $1,
			description = $2,
			recurrence_type = $3,
			starts_on = $4,
			every_n_days = $5,
			day_of_month = $6,
			specific_dates = $7,
			updated_at = $8
		WHERE id = $9
		RETURNING id, title, description, recurrence_type, starts_on, every_n_days, day_of_month, specific_dates, created_at, updated_at
	`

	specificDates, err := marshalSpecificDates(schedule.Recurrence.SpecificDates)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		schedule.Title,
		schedule.Description,
		schedule.Recurrence.Type,
		nullableDate(schedule.Recurrence.StartsOn),
		nullableInt(schedule.Recurrence.EveryNDays),
		nullableInt(schedule.Recurrence.DayOfMonth),
		specificDates,
		schedule.UpdatedAt,
		schedule.ID,
	)

	updated, err := scanSchedule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, scheduledomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *ScheduleRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM task_schedules WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return scheduledomain.ErrNotFound
	}

	return nil
}

func (r *ScheduleRepository) List(ctx context.Context) ([]scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, recurrence_type, starts_on, every_n_days, day_of_month, specific_dates, created_at, updated_at
		FROM task_schedules
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	schedules := make([]scheduledomain.Schedule, 0)
	for rows.Next() {
		schedule, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}

		schedules = append(schedules, *schedule)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return schedules, nil
}

type scheduleScanner interface {
	Scan(dest ...any) error
}

func scanSchedule(scanner scheduleScanner) (*scheduledomain.Schedule, error) {
	var (
		schedule          scheduledomain.Schedule
		recurrenceType    string
		startsOn          *time.Time
		everyNDays        *int
		dayOfMonth        *int
		specificDatesJSON []byte
	)

	if err := scanner.Scan(
		&schedule.ID,
		&schedule.Title,
		&schedule.Description,
		&recurrenceType,
		&startsOn,
		&everyNDays,
		&dayOfMonth,
		&specificDatesJSON,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	); err != nil {
		return nil, err
	}

	schedule.Recurrence.Type = scheduledomain.Type(recurrenceType)
	if startsOn != nil {
		schedule.Recurrence.StartsOn = dateutil.NormalizeDate(*startsOn)
	}
	if everyNDays != nil {
		schedule.Recurrence.EveryNDays = *everyNDays
	}
	if dayOfMonth != nil {
		schedule.Recurrence.DayOfMonth = *dayOfMonth
	}

	specificDates, err := unmarshalSpecificDates(specificDatesJSON)
	if err != nil {
		return nil, err
	}

	schedule.Recurrence.SpecificDates = specificDates

	return &schedule, nil
}

func marshalSpecificDates(dates []time.Time) ([]byte, error) {
	formatted := make([]string, 0, len(dates))
	for _, day := range dates {
		formatted = append(formatted, dateutil.FormatDate(day))
	}

	return json.Marshal(formatted)
}

func unmarshalSpecificDates(payload []byte) ([]time.Time, error) {
	if len(payload) == 0 {
		return nil, nil
	}

	var raw []string
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, err
	}

	dates := make([]time.Time, 0, len(raw))
	for _, value := range raw {
		day, err := dateutil.ParseDate(value)
		if err != nil {
			return nil, err
		}

		dates = append(dates, day)
	}

	return dates, nil
}

func nullableDate(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}

	normalized := dateutil.NormalizeDate(value)

	return &normalized
}

func nullableInt(value int) *int {
	if value == 0 {
		return nil
	}

	return &value
}
