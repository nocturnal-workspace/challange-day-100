package fitness

import "time"

type MockRepository struct{}

func (MockRepository) DailyLog(_ string, date time.Time, ibadahEnabled bool) DailyLog {
	run := RunLog{DistanceKM: 3.2, DurationMin: 22}
	return DailyLog{
		Date: date.Format("2006-01-02"),
		Run: run,
		Workout: Workout{Name: "Bodyweight circuit", Reps: 12, PreviousReps: 10, ProgressionDue: true},
		Calories: EstimateCalories(70, 8.3, run.DurationMin),
		Challenges: map[string]bool{
			"smoke_free": false,
			"no_refined_sugar": true,
			"on_time_sleep": false,
		},
		IbadahEnabled: ibadahEnabled,
	}
}
