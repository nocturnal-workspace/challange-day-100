package fitness

import "testing"

func TestEstimateCaloriesUsesWeightMETAndDuration(t *testing.T) {
	if got := EstimateCalories(70, 8.3, 22); got != 213 {
		t.Fatalf("EstimateCalories() = %d, want 213", got)
	}
}

func TestEstimateCaloriesRejectsNonPositiveInputs(t *testing.T) {
	if got := EstimateCalories(0, 8, 30); got != 0 {
		t.Fatalf("EstimateCalories() = %d, want 0 for zero weight", got)
	}
}
