import 'package:material_ui/material_ui.dart';

class FitnessSummary extends StatelessWidget {
  const FitnessSummary({super.key, required this.deloadDue});

  final bool deloadDue;

  @override
  Widget build(BuildContext context) => Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('Fitness', style: Theme.of(context).textTheme.titleLarge),
              const SizedBox(height: 8),
              const Text('Run · 3.2 km · 22 min'),
              const Text('Workout · Bodyweight circuit · 12 reps'),
              const Text('Progression · +2 reps from last session'),
              const SizedBox(height: 8),
              Text(
                deloadDue ? 'Recovery: deload week recommended' : 'Recovery: build steadily',
                style: TextStyle(
                  color: deloadDue ? Theme.of(context).colorScheme.error : null,
                ),
              ),
            ],
          ),
        ),
      );
}
