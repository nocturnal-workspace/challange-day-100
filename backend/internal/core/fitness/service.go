package fitness

import "time"

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) DailyLog(userID string, date time.Time, ibadahEnabled bool) DailyLog {
	return s.repository.DailyLog(userID, date, ibadahEnabled)
}

// EstimateCalories uses body weight, an activity MET value, and duration.
// It does not require body-fat measurements.
func EstimateCalories(weightKG, met float64, durationMin int) int {
	if weightKG <= 0 || met <= 0 || durationMin <= 0 {
		return 0
	}
	return int(weightKG * met * float64(durationMin) / 60)
}
