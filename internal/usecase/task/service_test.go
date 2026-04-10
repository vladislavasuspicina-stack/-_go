package task

import (
	"context"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/pkg/dateutil"
)

func TestCreateDefaultsScheduledForToToday(t *testing.T) {
	now := mustDate(t, "2026-04-06")
	repo := &stubTaskRepository{}
	service := NewService(repo, nil)
	service.now = func() time.Time { return now }

	created, err := service.Create(context.Background(), CreateInput{
		Title: "Prepare report",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.Status != taskdomain.StatusNew {
		t.Fatalf("status = %s, want %s", created.Status, taskdomain.StatusNew)
	}

	if got := dateutil.FormatDate(created.ScheduledFor); got != "2026-04-06" {
		t.Fatalf("scheduled_for = %s, want 2026-04-06", got)
	}
}

func TestListSyncsSchedulesToRequestedUpperBound(t *testing.T) {
	now := mustDate(t, "2026-04-06")
	repo := &stubTaskRepository{}
	scheduler := &stubScheduler{}
	service := NewService(repo, scheduler)
	service.now = func() time.Time { return now }

	target := mustDate(t, "2026-04-20")
	_, err := service.List(context.Background(), ListInput{
		ScheduledForTo: &target,
	})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if scheduler.lastTarget == nil {
		t.Fatalf("scheduler was not called")
	}

	if got := dateutil.FormatDate(*scheduler.lastTarget); got != "2026-04-20" {
		t.Fatalf("scheduler target = %s, want 2026-04-20", got)
	}
}

type stubTaskRepository struct {
	created []taskdomain.Task
}

func (r *stubTaskRepository) Create(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	created := *task
	created.ID = int64(len(r.created) + 1)
	r.created = append(r.created, created)

	return &created, nil
}

func (r *stubTaskRepository) GetByID(_ context.Context, _ int64) (*taskdomain.Task, error) {
	return nil, nil
}

func (r *stubTaskRepository) Update(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}

func (r *stubTaskRepository) Delete(_ context.Context, _ int64) error {
	return nil
}

func (r *stubTaskRepository) List(_ context.Context, _ ListFilter) ([]taskdomain.Task, error) {
	return nil, nil
}

type stubScheduler struct {
	lastTarget *time.Time
}

func (s *stubScheduler) SyncTasks(_ context.Context, to time.Time) error {
	target := dateutil.NormalizeDate(to)
	s.lastTarget = &target

	return nil
}

func mustDate(t *testing.T, raw string) time.Time {
	t.Helper()

	day, err := dateutil.ParseDate(raw)
	if err != nil {
		t.Fatalf("parse date %s: %v", raw, err)
	}

	return day
}
