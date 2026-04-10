package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/pkg/dateutil"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (schedule_id, title, description, status, scheduled_for, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, schedule_id, title, description, status, scheduled_for, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.ScheduleID,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledFor,
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, schedule_id, title, description, status, scheduled_for, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			scheduled_for = $4,
			updated_at = $5
		WHERE id = $6
		RETURNING id, schedule_id, title, description, status, scheduled_for, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledFor,
		task.UpdatedAt,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context, filter taskusecase.ListFilter) ([]taskdomain.Task, error) {
	query := `
		SELECT id, schedule_id, title, description, status, scheduled_for, created_at, updated_at
		FROM tasks
	`
	args := make([]any, 0, 2)
	clauses := make([]string, 0, 2)

	if filter.ScheduledForFrom != nil {
		clauses = append(clauses, "scheduled_for >= $1")
		args = append(args, *filter.ScheduledForFrom)
	}

	if filter.ScheduledForTo != nil {
		placeholder := "$2"
		if len(args) == 0 {
			placeholder = "$1"
		}

		clauses = append(clauses, "scheduled_for <= "+placeholder)
		args = append(args, *filter.ScheduledForTo)
	}

	if len(clauses) > 0 {
		query += " WHERE " + clauses[0]
		if len(clauses) == 2 {
			query += " AND " + clauses[1]
		}
	}

	query += " ORDER BY scheduled_for ASC, id DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) CreateGenerated(ctx context.Context, tasks []taskdomain.Task) error {
	const query = `
		INSERT INTO tasks (schedule_id, title, description, status, scheduled_for, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (schedule_id, scheduled_for) WHERE schedule_id IS NOT NULL DO NOTHING
	`

	for i := range tasks {
		task := tasks[i]
		if _, err := r.pool.Exec(
			ctx,
			query,
			task.ScheduleID,
			task.Title,
			task.Description,
			task.Status,
			task.ScheduledFor,
			task.CreatedAt,
			task.UpdatedAt,
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repository) DeleteScheduledFrom(ctx context.Context, scheduleID int64, from time.Time) error {
	const query = `
		DELETE FROM tasks
		WHERE schedule_id = $1 AND scheduled_for >= $2
	`

	_, err := r.pool.Exec(ctx, query, scheduleID, dateutil.NormalizeDate(from))

	return err
}

func (r *Repository) GetLastScheduledFor(ctx context.Context, scheduleID int64) (*time.Time, error) {
	const query = `
		SELECT scheduled_for
		FROM tasks
		WHERE schedule_id = $1
		ORDER BY scheduled_for DESC
		LIMIT 1
	`

	var scheduledFor time.Time
	err := r.pool.QueryRow(ctx, query, scheduleID).Scan(&scheduledFor)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	normalized := dateutil.NormalizeDate(scheduledFor)

	return &normalized, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task         taskdomain.Task
		status       string
		scheduledFor time.Time
	)

	if err := scanner.Scan(
		&task.ID,
		&task.ScheduleID,
		&task.Title,
		&task.Description,
		&status,
		&scheduledFor,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.ScheduledFor = dateutil.NormalizeDate(scheduledFor)

	return &task, nil
}
