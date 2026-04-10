package handlers

import (
	"fmt"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
	"example.com/taskservice/internal/pkg/dateutil"
	scheduleusecase "example.com/taskservice/internal/usecase/schedule"
)

type taskMutationDTO struct {
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	ScheduledFor string            `json:"scheduled_for"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	ScheduleID   *int64            `json:"schedule_id,omitempty"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	ScheduledFor string            `json:"scheduled_for"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type scheduleMutationDTO struct {
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Recurrence  scheduleRecurrenceDTO `json:"recurrence"`
}

type scheduleDTO struct {
	ID          int64                 `json:"id"`
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Recurrence  scheduleRecurrenceDTO `json:"recurrence"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
}

type scheduleRecurrenceDTO struct {
	Type          scheduledomain.Type `json:"type"`
	StartsOn      string              `json:"starts_on,omitempty"`
	EveryNDays    int                 `json:"every_n_days,omitempty"`
	DayOfMonth    int                 `json:"day_of_month,omitempty"`
	SpecificDates []string            `json:"specific_dates,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:           task.ID,
		ScheduleID:   task.ScheduleID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		ScheduledFor: dateutil.FormatDate(task.ScheduledFor),
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}

func newScheduleDTO(schedule *scheduledomain.Schedule) scheduleDTO {
	return scheduleDTO{
		ID:          schedule.ID,
		Title:       schedule.Title,
		Description: schedule.Description,
		Recurrence:  newScheduleRecurrenceDTO(schedule.Recurrence),
		CreatedAt:   schedule.CreatedAt,
		UpdatedAt:   schedule.UpdatedAt,
	}
}

func newScheduleRecurrenceDTO(recurrence scheduledomain.Recurrence) scheduleRecurrenceDTO {
	dto := scheduleRecurrenceDTO{
		Type:       recurrence.Type,
		EveryNDays: recurrence.EveryNDays,
		DayOfMonth: recurrence.DayOfMonth,
	}

	if !recurrence.StartsOn.IsZero() {
		dto.StartsOn = dateutil.FormatDate(recurrence.StartsOn)
	}

	if len(recurrence.SpecificDates) > 0 {
		dto.SpecificDates = make([]string, 0, len(recurrence.SpecificDates))
		for _, day := range recurrence.SpecificDates {
			dto.SpecificDates = append(dto.SpecificDates, dateutil.FormatDate(day))
		}
	}

	return dto
}

func scheduleInputFromDTO(dto scheduleMutationDTO) (scheduleusecase.CreateInput, error) {
	recurrence, err := recurrenceInputFromDTO(dto.Recurrence)
	if err != nil {
		return scheduleusecase.CreateInput{}, err
	}

	return scheduleusecase.CreateInput{
		Title:       dto.Title,
		Description: dto.Description,
		Recurrence:  recurrence,
	}, nil
}

func scheduleUpdateInputFromDTO(dto scheduleMutationDTO) (scheduleusecase.UpdateInput, error) {
	recurrence, err := recurrenceInputFromDTO(dto.Recurrence)
	if err != nil {
		return scheduleusecase.UpdateInput{}, err
	}

	return scheduleusecase.UpdateInput{
		Title:       dto.Title,
		Description: dto.Description,
		Recurrence:  recurrence,
	}, nil
}

func recurrenceInputFromDTO(dto scheduleRecurrenceDTO) (scheduleusecase.RecurrenceInput, error) {
	input := scheduleusecase.RecurrenceInput{
		Type:       dto.Type,
		EveryNDays: dto.EveryNDays,
		DayOfMonth: dto.DayOfMonth,
	}

	if dto.StartsOn != "" {
		startsOn, err := dateutil.ParseDate(dto.StartsOn)
		if err != nil {
			return scheduleusecase.RecurrenceInput{}, fmt.Errorf("invalid recurrence.starts_on")
		}

		input.StartsOn = startsOn
	}

	if len(dto.SpecificDates) > 0 {
		input.SpecificDates = make([]time.Time, 0, len(dto.SpecificDates))
		for _, raw := range dto.SpecificDates {
			day, err := dateutil.ParseDate(raw)
			if err != nil {
				return scheduleusecase.RecurrenceInput{}, fmt.Errorf("invalid recurrence.specific_dates")
			}

			input.SpecificDates = append(input.SpecificDates, day)
		}
	}

	return input, nil
}
