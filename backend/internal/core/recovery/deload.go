package recovery

import "time"

const (
	MinimumDeloadDays = 30
	MaximumDeloadDays = 50
	DefaultDeloadDays = 40
)

// Due reports whether a deload week should begin based on the configured
// cadence. Out-of-range cadence values use the safe default.
func Due(lastDeload, now time.Time, cadenceDays int) bool {
	if cadenceDays < MinimumDeloadDays || cadenceDays > MaximumDeloadDays {
		cadenceDays = DefaultDeloadDays
	}
	return !now.Before(lastDeload) && now.Sub(lastDeload) >= time.Duration(cadenceDays)*24*time.Hour
}
