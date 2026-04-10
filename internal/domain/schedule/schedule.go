package schedule

import (
	"time"

	"example.com/taskservice/internal/pkg/dateutil"
)

type Type string

const (
	TypeDaily         Type = "daily"
	TypeMonthly       Type = "monthly"
	TypeSpecificDates Type = "specific_dates"
	TypeOddDays       Type = "odd_days"
	TypeEvenDays      Type = "even_days"
)

type Schedule struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Recurrence  Recurrence `json:"recurrence"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Recurrence struct {
	Type          Type        `json:"type"`
	StartsOn      time.Time   `json:"starts_on"`
	EveryNDays    int         `json:"every_n_days,omitempty"`
	DayOfMonth    int         `json:"day_of_month,omitempty"`
	SpecificDates []time.Time `json:"specific_dates,omitempty"`
}

func (t Type) Valid() bool {
	switch t {
	case TypeDaily, TypeMonthly, TypeSpecificDates, TypeOddDays, TypeEvenDays:
		return true
	default:
		return false
	}
}

func (r Recurrence) OccursOn(day time.Time) bool {
	day = dateutil.NormalizeDate(day)

	switch r.Type {
	case TypeDaily:
		if day.Before(r.StartsOn) {
			return false
		}

		distance := int(day.Sub(r.StartsOn).Hours() / 24)

		return distance%r.EveryNDays == 0
	case TypeMonthly:
		return !day.Before(r.StartsOn) && day.Day() == r.DayOfMonth
	case TypeSpecificDates:
		for _, candidate := range r.SpecificDates {
			if dateutil.NormalizeDate(candidate).Equal(day) {
				return true
			}
		}

		return false
	case TypeOddDays:
		return !day.Before(r.StartsOn) && day.Day()%2 == 1
	case TypeEvenDays:
		return !day.Before(r.StartsOn) && day.Day()%2 == 0
	default:
		return false
	}
}
