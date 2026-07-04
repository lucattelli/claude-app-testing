package web

import "time"

const DateLayout = "2006-01-02"

func Today() string {
	return time.Now().Format(DateLayout)
}

// FormatDate renders an ISO date (2006-01-02) or an RFC3339 timestamp as a
// short human-friendly form, e.g. "Jan 2, 2026". Falls back to the raw
// string if it doesn't parse as either.
func FormatDate(iso string) string {
	if t, err := time.Parse(DateLayout, iso); err == nil {
		return t.Format("Jan 2, 2006")
	}
	if t, err := time.Parse(time.RFC3339, iso); err == nil {
		return t.Format("Jan 2, 2006")
	}
	return iso
}
