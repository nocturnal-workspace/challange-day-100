package fitness

import "time"

type RunLog struct {
	DistanceKM float64 `json:"distance_km"`
	DurationMin int     `json:"duration_min"`
}

type Workout struct {
	Name           string `json:"name"`
	Reps           int    `json:"reps"`
	PreviousReps   int    `json:"previous_reps"`
	ProgressionDue bool   `json:"progression_due"`
}

type DailyLog struct {
	Date        string   `json:"date"`
	Run         RunLog   `json:"run"`
	Workout     Workout  `json:"workout"`
	Calories    int      `json:"estimated_calories"`
	Challenges  map[string]bool `json:"challenges"`
	IbadahEnabled bool   `json:"is_ibadah_module_enabled"`
}

type Repository interface {
	DailyLog(userID string, date time.Time, ibadahEnabled bool) DailyLog
}
