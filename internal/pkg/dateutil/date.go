package dateutil

import "time"

const Layout = "2006-01-02"

func NormalizeDate(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}

	year, month, day := value.UTC().Date()

	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func ParseDate(value string) (time.Time, error) {
	parsed, err := time.Parse(Layout, value)
	if err != nil {
		return time.Time{}, err
	}

	return NormalizeDate(parsed), nil
}

func FormatDate(value time.Time) string {
	return NormalizeDate(value).Format(Layout)
}

func NextDate(value time.Time) time.Time {
	return NormalizeDate(value).AddDate(0, 0, 1)
}

func MaxDate(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}

	return b
}
