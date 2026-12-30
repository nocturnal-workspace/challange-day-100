import 'package:material_ui/material_ui.dart';

class ChallengeChecklist extends StatefulWidget {
  const ChallengeChecklist({super.key});

  @override
  State<ChallengeChecklist> createState() => _ChallengeChecklistState();
}

class _ChallengeChecklistState extends State<ChallengeChecklist> {
  final Map<String, bool> _done = {
    'Smoke-free today': false,
    'No refined sugar / processed carbs': true,
    'Went to bed on time': false,
  };

  @override
  Widget build(BuildContext context) => Card(
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
                child: Text('Daily challenges',
                    style: Theme.of(context).textTheme.titleLarge),
              ),
              ..._done.keys.map(
                (label) => CheckboxListTile(
                  title: Text(label),
                  value: _done[label],
                  onChanged: (value) => setState(() => _done[label] = value ?? false),
                ),
              ),
            ],
          ),
        ),
      );
}
