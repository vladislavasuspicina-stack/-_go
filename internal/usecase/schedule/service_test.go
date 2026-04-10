package schedule

import (
	"context"
	"testing"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/pkg/dateutil"
)

func TestCreateGeneratesTasksForToday(t *testing.T) {
	now := mustDate(t, "2026-04-06")
	scheduleRepo := newInMemoryScheduleRepo()
	taskRepo := &inMemoryTaskRepo{}
	service := NewService(scheduleRepo, taskRepo)
	service.now = func() time.Time { return now }

	created, err := service.Create(context.Background(), CreateInput{
		Title:       "Daily calls",
		Description: "Call patients",
		Recurrence: RecurrenceInput{
			Type:       scheduledomain.TypeDaily,
			StartsOn:   now,
			EveryNDays: 1,
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID == 0 {
		t.Fatalf("Create() returned zero ID")
	}

	if len(taskRepo.tasks) != 1 {
		t.Fatalf("generated tasks = %d, want 1", len(taskRepo.tasks))
	}

	if got := dateutil.FormatDate(taskRepo.tasks[0].ScheduledFor); got != "2026-04-06" {
		t.Fatalf("generated scheduled_for = %s, want 2026-04-06", got)
	}
}

func TestSyncTasksDoesNotDuplicateOccurrences(t *testing.T) {
	now := mustDate(t, "2026-04-06")
	scheduleRepo := newInMemoryScheduleRepo()
	taskRepo := &inMemoryTaskRepo{}
	service := NewService(scheduleRepo, taskRepo)
	service.now = func() time.Time { return now }

	_, err := scheduleRepo.Create(context.Background(), &scheduledomain.Schedule{
		Title:       "Every other day",
		Description: "Check inventory",
		Recurrence: scheduledomain.Recurrence{
			Type:       scheduledomain.TypeDaily,
			StartsOn:   now,
			EveryNDays: 2,
		},
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("seed schedule: %v", err)
	}

	target := mustDate(t, "2026-04-10")
	if err := service.SyncTasks(context.Background(), target); err != nil {
		t.Fatalf("SyncTasks() error = %v", err)
	}

	if err := service.SyncTasks(context.Background(), target); err != nil {
		t.Fatalf("second SyncTasks() error = %v", err)
	}

	if len(taskRepo.tasks) != 3 {
		t.Fatalf("generated tasks = %d, want 3", len(taskRepo.tasks))
	}
}

func TestUpdateRemovesFutureGeneratedTasks(t *testing.T) {
	now := mustDate(t, "2026-04-06")
	scheduleRepo := newInMemoryScheduleRepo()
	taskRepo := &inMemoryTaskRepo{
		tasks: []taskdomain.Task{
			{ID: 1, ScheduleID: ptrInt64(1), ScheduledFor: mustDate(t, "2026-04-06")},
			{ID: 2, ScheduleID: ptrInt64(1), ScheduledFor: mustDate(t, "2026-04-07")},
			{ID: 3, ScheduleID: ptrInt64(1), ScheduledFor: mustDate(t, "2026-04-08")},
		},
	}
	service := NewService(scheduleRepo, taskRepo)
	service.now = func() time.Time { return now }

	_, err := scheduleRepo.Create(context.Background(), &scheduledomain.Schedule{
		ID:          1,
		Title:       "Old title",
		Description: "Old description",
		Recurrence: scheduledomain.Recurrence{
			Type:       scheduledomain.TypeDaily,
			StartsOn:   now,
			EveryNDays: 1,
		},
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("seed schedule: %v", err)
	}

	_, err = service.Update(context.Background(), 1, UpdateInput{
		Title:       "Updated title",
		Description: "Updated description",
		Recurrence: RecurrenceInput{
			Type:       scheduledomain.TypeMonthly,
			StartsOn:   now,
			DayOfMonth: 10,
		},
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if len(taskRepo.tasks) != 1 {
		t.Fatalf("remaining tasks = %d, want 1", len(taskRepo.tasks))
	}

	if got := dateutil.FormatDate(taskRepo.tasks[0].ScheduledFor); got != "2026-04-06" {
		t.Fatalf("remaining task date = %s, want 2026-04-06", got)
	}
}

type inMemoryScheduleRepo struct {
	nextID    int64
	schedules map[int64]scheduledomain.Schedule
}

func newInMemoryScheduleRepo() *inMemoryScheduleRepo {
	return &inMemoryScheduleRepo{
		nextID:    1,
		schedules: make(map[int64]scheduledomain.Schedule),
	}
}

func (r *inMemoryScheduleRepo) Create(_ context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	created := *schedule
	created.ID = r.nextID
	r.nextID++
	r.schedules[created.ID] = created

	return &created, nil
}

func (r *inMemoryScheduleRepo) GetByID(_ context.Context, id int64) (*scheduledomain.Schedule, error) {
	schedule, ok := r.schedules[id]
	if !ok {
		return nil, scheduledomain.ErrNotFound
	}

	copy := schedule

	return &copy, nil
}

func (r *inMemoryScheduleRepo) Update(_ context.Context, schedule *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	existing, ok := r.schedules[schedule.ID]
	if !ok {
		return nil, scheduledomain.ErrNotFound
	}

	updated := *schedule
	updated.CreatedAt = existing.CreatedAt
	r.schedules[schedule.ID] = updated

	return &updated, nil
}

func (r *inMemoryScheduleRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.schedules[id]; !ok {
		return scheduledomain.ErrNotFound
	}

	delete(r.schedules, id)

	return nil
}

func (r *inMemoryScheduleRepo) List(_ context.Context) ([]scheduledomain.Schedule, error) {
	schedules := make([]scheduledomain.Schedule, 0, len(r.schedules))
	for _, schedule := range r.schedules {
		schedules = append(schedules, schedule)
	}

	return schedules, nil
}

type inMemoryTaskRepo struct {
	tasks []taskdomain.Task
}

func (r *inMemoryTaskRepo) CreateGenerated(_ context.Context, tasks []taskdomain.Task) error {
	for _, task := range tasks {
		if r.exists(task.ScheduleID, task.ScheduledFor) {
			continue
		}

		task.ID = int64(len(r.tasks) + 1)
		r.tasks = append(r.tasks, task)
	}

	return nil
}

func (r *inMemoryTaskRepo) DeleteScheduledFrom(_ context.Context, scheduleID int64, from time.Time) error {
	filtered := make([]taskdomain.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		if task.ScheduleID != nil && *task.ScheduleID == scheduleID && !task.ScheduledFor.Before(dateutil.NormalizeDate(from)) {
			continue
		}

		filtered = append(filtered, task)
	}

	r.tasks = filtered

	return nil
}

func (r *inMemoryTaskRepo) GetLastScheduledFor(_ context.Context, scheduleID int64) (*time.Time, error) {
	var last *time.Time
	for _, task := range r.tasks {
		if task.ScheduleID == nil || *task.ScheduleID != scheduleID {
			continue
		}

		normalized := dateutil.NormalizeDate(task.ScheduledFor)
		if last == nil || normalized.After(*last) {
			day := normalized
			last = &day
		}
	}

	return last, nil
}

func (r *inMemoryTaskRepo) exists(scheduleID *int64, day time.Time) bool {
	for _, task := range r.tasks {
		if task.ScheduleID == nil || scheduleID == nil {
			continue
		}

		if *task.ScheduleID == *scheduleID && task.ScheduledFor.Equal(dateutil.NormalizeDate(day)) {
			return true
		}
	}

	return false
}

func ptrInt64(value int64) *int64 {
	return &value
}

func mustDate(t *testing.T, raw string) time.Time {
	t.Helper()

	day, err := dateutil.ParseDate(raw)
	if err != nil {
		t.Fatalf("parse date %s: %v", raw, err)
	}

	return day
}
