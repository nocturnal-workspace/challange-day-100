import 'package:material_ui/material_ui.dart';

class ShareCard extends StatefulWidget {
  const ShareCard({super.key});

  @override
  State<ShareCard> createState() => _ShareCardState();
}

class _ShareCardState extends State<ShareCard> {
  bool _hideSensitive = true;

  @override
  Widget build(BuildContext context) => Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('Achievement seal', style: Theme.of(context).textTheme.titleLarge),
              const SizedBox(height: 10),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(18),
                decoration: BoxDecoration(
                  border: Border.all(color: Theme.of(context).colorScheme.primary),
                  borderRadius: BorderRadius.circular(16),
                ),
                child: Text(
                  _hideSensitive
                      ? '✦ DAILY GRIMOIRE ✦\nA steady day, well earned.'
                      : '✦ DAILY GRIMOIRE ✦\nRun: 3.2 km · Workout: 12 reps',
                  textAlign: TextAlign.center,
                ),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: const Text('Hide sensitive data before sharing'),
                value: _hideSensitive,
                onChanged: (value) => setState(() => _hideSensitive = value),
              ),
              const Text('Preview only · connect a platform share action as needed.'),
            ],
          ),
        ),
      );
}
