import 'package:material_ui/material_ui.dart';

import 'core/app_theme.dart';
import 'core/local_store.dart';
import 'core/recovery.dart';
import 'features/challenges/challenge_checklist.dart';
import 'features/fitness/fitness_summary.dart';
import 'features/share_card/share_card.dart';
import 'modules/ibadah/ibadah_page.dart';

void main() {
  runApp(const FitnessApp());
}

class FitnessApp extends StatelessWidget {
  const FitnessApp({super.key});

  @override
  Widget build(BuildContext context) => MaterialApp(
        title: 'Day 100',
        theme: AppTheme.light,
        home: const DashboardPage(),
      );
}

class DashboardPage extends StatefulWidget {
  const DashboardPage({super.key});

  @override
  State<DashboardPage> createState() => _DashboardPageState();
}

class _DashboardPageState extends State<DashboardPage> {
  bool get _ibadahEnabled =>
      LocalStore.instance.read<bool>('isIbadahModuleEnabled') ?? false;
  int _tabIndex = 0;

  @override
  Widget build(BuildContext context) {
    final destinations = <Widget>[
      const _DailyOverview(),
      const _SettingsPage(),
      if (_ibadahEnabled) const IbadahPage(),
    ];
    final labels = <NavigationDestination>[
      const NavigationDestination(icon: Icon(Icons.today), label: 'Today'),
      const NavigationDestination(icon: Icon(Icons.settings), label: 'Settings'),
      if (_ibadahEnabled)
        const NavigationDestination(icon: Icon(Icons.self_improvement), label: 'Ibadah'),
    ];
    if (_tabIndex >= destinations.length) _tabIndex = 0;

    return Scaffold(
      appBar: AppBar(title: const Text('Day 100 · Daily practice')),
      body: destinations[_tabIndex],
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tabIndex,
        destinations: labels,
        onDestinationSelected: (index) => setState(() => _tabIndex = index),
      ),
    );
  }
}

class _DailyOverview extends StatelessWidget {
  const _DailyOverview();

  @override
  Widget build(BuildContext context) {
    final lastDeloadValue =
        LocalStore.instance.read<String>('lastDeloadAt');
    final lastDeload =
        lastDeloadValue == null ? null : DateTime.tryParse(lastDeloadValue);
    final deloadDue = lastDeload != null &&
        isDeloadWeekDue(lastDeload, DateTime.now());
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        const Text('Small steps compound.'),
        const SizedBox(height: 12),
        FitnessSummary(deloadDue: deloadDue),
        const ChallengeChecklist(),
        const ShareCard(),
      ],
    );
  }
}

class _SettingsPage extends StatefulWidget {
  const _SettingsPage();

  @override
  State<_SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<_SettingsPage> {
  @override
  Widget build(BuildContext context) {
    final enabled =
        LocalStore.instance.read<bool>('isIbadahModuleEnabled') ?? false;
    return ListView(
      children: [
        SwitchListTile(
          title: const Text('Enable ibadah module'),
          subtitle: const Text('Adds an optional tab to your navigation.'),
          value: enabled,
          onChanged: (value) {
            LocalStore.instance.write('isIbadahModuleEnabled', value);
            setState(() {});
            (context.findAncestorStateOfType<_DashboardPageState>())
                ?.setState(() {});
          },
        ),
      ],
    );
  }
}
