package schedule

import (
	"context"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]scheduledomain.Schedule, error)
}

type TaskRepository interface {
	CreateGenerated(ctx context.Context, tasks []taskdomain.Task) error
	DeleteScheduledFrom(ctx context.Context, scheduleID int64, from time.Time) error
	GetLastScheduledFor(ctx context.Context, scheduleID int64) (*time.Time, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*scheduledomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*scheduledomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]scheduledomain.Schedule, error)
	SyncTasks(ctx context.Context, to time.Time) error
}

type CreateInput struct {
	Title       string
	Description string
	Recurrence  RecurrenceInput
}

type UpdateInput struct {
	Title       string
	Description string
	Recurrence  RecurrenceInput
}

type RecurrenceInput struct {
	Type          scheduledomain.Type
	StartsOn      time.Time
	EveryNDays    int
	DayOfMonth    int
	SpecificDates []time.Time
}
