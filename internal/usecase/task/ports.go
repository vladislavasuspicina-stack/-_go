package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter ListFilter) ([]taskdomain.Task, error)
}

type Scheduler interface {
	SyncTasks(ctx context.Context, to time.Time) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, input ListInput) ([]taskdomain.Task, error)
}

type CreateInput struct {
	Title        string
	Description  string
	Status       taskdomain.Status
	ScheduledFor time.Time
}

type UpdateInput struct {
	Title        string
	Description  string
	Status       taskdomain.Status
	ScheduledFor time.Time
}

type ListInput struct {
	ScheduledForFrom *time.Time
	ScheduledForTo   *time.Time
}

type ListFilter struct {
	ScheduledForFrom *time.Time
	ScheduledForTo   *time.Time
}
