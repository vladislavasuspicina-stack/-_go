package schedule

import (
	"testing"
	"time"

	"example.com/taskservice/internal/pkg/dateutil"
)

func TestRecurrenceOccursOn(t *testing.T) {
	t.Run("daily", func(t *testing.T) {
		recurrence := Recurrence{
			Type:       TypeDaily,
			StartsOn:   mustDate(t, "2026-04-06"),
			EveryNDays: 2,
		}

		assertOccurs(t, recurrence, "2026-04-05", false)
		assertOccurs(t, recurrence, "2026-04-06", true)
		assertOccurs(t, recurrence, "2026-04-07", false)
		assertOccurs(t, recurrence, "2026-04-08", true)
	})

	t.Run("monthly", func(t *testing.T) {
		recurrence := Recurrence{
			Type:       TypeMonthly,
			StartsOn:   mustDate(t, "2026-04-10"),
			DayOfMonth: 15,
		}

		assertOccurs(t, recurrence, "2026-04-09", false)
		assertOccurs(t, recurrence, "2026-04-15", true)
		assertOccurs(t, recurrence, "2026-05-15", true)
	})

	t.Run("specific dates", func(t *testing.T) {
		recurrence := Recurrence{
			Type: TypeSpecificDates,
			SpecificDates: []time.Time{
				mustDate(t, "2026-04-08"),
				mustDate(t, "2026-04-10"),
			},
		}

		assertOccurs(t, recurrence, "2026-04-07", false)
		assertOccurs(t, recurrence, "2026-04-08", true)
		assertOccurs(t, recurrence, "2026-04-10", true)
	})

	t.Run("odd days", func(t *testing.T) {
		recurrence := Recurrence{
			Type:     TypeOddDays,
			StartsOn: mustDate(t, "2026-04-06"),
		}

		assertOccurs(t, recurrence, "2026-04-05", false)
		assertOccurs(t, recurrence, "2026-04-06", false)
		assertOccurs(t, recurrence, "2026-04-07", true)
	})

	t.Run("even days", func(t *testing.T) {
		recurrence := Recurrence{
			Type:     TypeEvenDays,
			StartsOn: mustDate(t, "2026-04-07"),
		}

		assertOccurs(t, recurrence, "2026-04-07", false)
		assertOccurs(t, recurrence, "2026-04-08", true)
		assertOccurs(t, recurrence, "2026-04-10", true)
	})
}

func assertOccurs(t *testing.T, recurrence Recurrence, rawDay string, expected bool) {
	t.Helper()

	if actual := recurrence.OccursOn(mustDate(t, rawDay)); actual != expected {
		t.Fatalf("OccursOn(%s) = %v, want %v", rawDay, actual, expected)
	}
}

func mustDate(t *testing.T, raw string) time.Time {
	t.Helper()

	day, err := dateutil.ParseDate(raw)
	if err != nil {
		t.Fatalf("parse date %s: %v", raw, err)
	}

	return day
}
