const _minimumDeloadDays = 30;
const _maximumDeloadDays = 50;
const _defaultDeloadDays = 40;

bool isDeloadWeekDue(
  DateTime lastDeload,
  DateTime now, {
  int cadenceDays = _defaultDeloadDays,
}) {
  final cadence = cadenceDays < _minimumDeloadDays ||
          cadenceDays > _maximumDeloadDays
      ? _defaultDeloadDays
      : cadenceDays;
  return !now.isBefore(lastDeload) &&
      now.difference(lastDeload) >= Duration(days: cadence);
}
