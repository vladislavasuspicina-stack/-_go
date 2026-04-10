package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/pkg/dateutil"
)

type Service struct {
	repo      Repository
	scheduler Scheduler
	now       func() time.Time
}

func NewService(repo Repository, scheduler Scheduler) *Service {
	return &Service{
		repo:      repo,
		scheduler: scheduler,
		now:       func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	if input.ScheduledFor.IsZero() {
		input.ScheduledFor = s.today()
	}

	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		ScheduledFor: normalized.ScheduledFor,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	if input.ScheduledFor.IsZero() {
		input.ScheduledFor = s.today()
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:           id,
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		ScheduledFor: normalized.ScheduledFor,
		UpdatedAt:    s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, input ListInput) ([]taskdomain.Task, error) {
	normalized, err := validateListInput(input)
	if err != nil {
		return nil, err
	}

	target := s.today()
	if normalized.ScheduledForTo != nil {
		target = *normalized.ScheduledForTo
	}

	if s.scheduler != nil {
		if err := s.scheduler.SyncTasks(ctx, target); err != nil {
			return nil, err
		}
	}

	return s.repo.List(ctx, ListFilter(normalized))
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.ScheduledFor = dateutil.NormalizeDate(input.ScheduledFor)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.ScheduledFor = dateutil.NormalizeDate(input.ScheduledFor)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateListInput(input ListInput) (ListInput, error) {
	if input.ScheduledForFrom != nil {
		normalized := dateutil.NormalizeDate(*input.ScheduledForFrom)
		input.ScheduledForFrom = &normalized
	}

	if input.ScheduledForTo != nil {
		normalized := dateutil.NormalizeDate(*input.ScheduledForTo)
		input.ScheduledForTo = &normalized
	}

	if input.ScheduledForFrom != nil && input.ScheduledForTo != nil && input.ScheduledForFrom.After(*input.ScheduledForTo) {
		return ListInput{}, fmt.Errorf("%w: scheduled_for_from must be before or equal to scheduled_for_to", ErrInvalidInput)
	}

	return input, nil
}

func (s *Service) today() time.Time {
	return dateutil.NormalizeDate(s.now())
}
