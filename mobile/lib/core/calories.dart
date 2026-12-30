/// Estimates exercise calories using body weight, MET, and duration.
/// No body-fat percentage is needed.
int estimateCalories({
  required double weightKg,
  required double met,
  required int durationMinutes,
}) {
  if (weightKg <= 0 || met <= 0 || durationMinutes <= 0) return 0;
  return (weightKg * met * durationMinutes / 60).round();
}
