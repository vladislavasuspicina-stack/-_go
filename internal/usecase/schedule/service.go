package schedule

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/pkg/dateutil"
)

type Service struct {
	scheduleRepo ScheduleRepository
	taskRepo     TaskRepository
	now          func() time.Time
}

func NewService(scheduleRepo ScheduleRepository, taskRepo TaskRepository) *Service {
	return &Service{
		scheduleRepo: scheduleRepo,
		taskRepo:     taskRepo,
		now:          func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*scheduledomain.Schedule, error) {
	normalized, err := validateCreateInput(input, s.today())
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &scheduledomain.Schedule{
		Title:       normalized.Title,
		Description: normalized.Description,
		Recurrence:  recurrenceFromInput(normalized.Recurrence),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.scheduleRepo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if err := s.syncSchedule(ctx, created, s.today()); err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.scheduleRepo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input, s.today())
	if err != nil {
		return nil, err
	}

	model := &scheduledomain.Schedule{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Recurrence:  recurrenceFromInput(normalized.Recurrence),
		UpdatedAt:   s.now(),
	}

	updated, err := s.scheduleRepo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	if err := s.taskRepo.DeleteScheduledFrom(ctx, id, dateutil.NextDate(s.today())); err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	if err := s.taskRepo.DeleteScheduledFrom(ctx, id, dateutil.NextDate(s.today())); err != nil {
		return err
	}

	return s.scheduleRepo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]scheduledomain.Schedule, error) {
	return s.scheduleRepo.List(ctx)
}

func (s *Service) SyncTasks(ctx context.Context, to time.Time) error {
	target := dateutil.NormalizeDate(to)
	today := s.today()
	if target.Before(today) {
		target = today
	}

	schedules, err := s.scheduleRepo.List(ctx)
	if err != nil {
		return err
	}

	for i := range schedules {
		if err := s.syncSchedule(ctx, &schedules[i], target); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) syncSchedule(ctx context.Context, schedule *scheduledomain.Schedule, target time.Time) error {
	start := s.syncStart(schedule)
	if start.After(target) {
		return nil
	}

	lastScheduledFor, err := s.taskRepo.GetLastScheduledFor(ctx, schedule.ID)
	if err != nil {
		return err
	}

	if lastScheduledFor != nil {
		nextMissing := dateutil.NextDate(*lastScheduledFor)
		if nextMissing.After(start) {
			start = nextMissing
		}
	}

	if start.After(target) {
		return nil
	}

	now := s.now()
	tasks := make([]taskdomain.Task, 0)
	for day := start; !day.After(target); day = dateutil.NextDate(day) {
		if !schedule.Recurrence.OccursOn(day) {
			continue
		}

		scheduleID := schedule.ID
		tasks = append(tasks, taskdomain.Task{
			ScheduleID:   &scheduleID,
			Title:        schedule.Title,
			Description:  schedule.Description,
			Status:       taskdomain.StatusNew,
			ScheduledFor: day,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}

	if len(tasks) == 0 {
		return nil
	}

	return s.taskRepo.CreateGenerated(ctx, tasks)
}

func (s *Service) syncStart(schedule *scheduledomain.Schedule) time.Time {
	today := s.today()

	switch schedule.Recurrence.Type {
	case scheduledomain.TypeSpecificDates:
		return today
	default:
		return dateutil.MaxDate(today, schedule.Recurrence.StartsOn)
	}
}

func (s *Service) today() time.Time {
	return dateutil.NormalizeDate(s.now())
}

func validateCreateInput(input CreateInput, today time.Time) (CreateInput, error) {
	return normalizeInput(input, today)
}

func validateUpdateInput(input UpdateInput, today time.Time) (UpdateInput, error) {
	normalized, err := normalizeInput(CreateInput(input), today)
	if err != nil {
		return UpdateInput{}, err
	}

	return UpdateInput(normalized), nil
}

func normalizeInput(input CreateInput, today time.Time) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	recurrence, err := normalizeRecurrence(input.Recurrence, today)
	if err != nil {
		return CreateInput{}, err
	}

	input.Recurrence = recurrence

	return input, nil
}

func normalizeRecurrence(input RecurrenceInput, today time.Time) (RecurrenceInput, error) {
	if !input.Type.Valid() {
		return RecurrenceInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	input.StartsOn = dateutil.NormalizeDate(input.StartsOn)

	switch input.Type {
	case scheduledomain.TypeDaily:
		if input.StartsOn.IsZero() {
			return RecurrenceInput{}, fmt.Errorf("%w: starts_on is required for daily schedules", ErrInvalidInput)
		}

		if input.EveryNDays <= 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: every_n_days must be positive", ErrInvalidInput)
		}

		input.DayOfMonth = 0
		input.SpecificDates = nil
	case scheduledomain.TypeMonthly:
		if input.StartsOn.IsZero() {
			return RecurrenceInput{}, fmt.Errorf("%w: starts_on is required for monthly schedules", ErrInvalidInput)
		}

		if input.DayOfMonth < 1 || input.DayOfMonth > 30 {
			return RecurrenceInput{}, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}

		input.EveryNDays = 0
		input.SpecificDates = nil
	case scheduledomain.TypeSpecificDates:
		if len(input.SpecificDates) == 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}

		input.StartsOn = time.Time{}
		input.EveryNDays = 0
		input.DayOfMonth = 0
		input.SpecificDates = normalizeSpecificDates(input.SpecificDates)

		for _, day := range input.SpecificDates {
			if day.Before(today) {
				return RecurrenceInput{}, fmt.Errorf("%w: specific_dates cannot contain past dates", ErrInvalidInput)
			}
		}
	case scheduledomain.TypeOddDays, scheduledomain.TypeEvenDays:
		if input.StartsOn.IsZero() {
			return RecurrenceInput{}, fmt.Errorf("%w: starts_on is required for odd/even schedules", ErrInvalidInput)
		}

		input.EveryNDays = 0
		input.DayOfMonth = 0
		input.SpecificDates = nil
	default:
		return RecurrenceInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	return input, nil
}

func normalizeSpecificDates(dates []time.Time) []time.Time {
	unique := make(map[string]time.Time, len(dates))
	for _, day := range dates {
		normalized := dateutil.NormalizeDate(day)
		unique[dateutil.FormatDate(normalized)] = normalized
	}

	result := make([]time.Time, 0, len(unique))
	for _, day := range unique {
		result = append(result, day)
	}

	slices.SortFunc(result, func(a, b time.Time) int {
		switch {
		case a.Before(b):
			return -1
		case a.After(b):
			return 1
		default:
			return 0
		}
	})

	return result
}

func recurrenceFromInput(input RecurrenceInput) scheduledomain.Recurrence {
	return scheduledomain.Recurrence{
		Type:          input.Type,
		StartsOn:      input.StartsOn,
		EveryNDays:    input.EveryNDays,
		DayOfMonth:    input.DayOfMonth,
		SpecificDates: append([]time.Time(nil), input.SpecificDates...),
	}
}
