import 'package:material_ui/material_ui.dart';

class IbadahPage extends StatelessWidget {
  const IbadahPage({super.key});

  @override
  Widget build(BuildContext context) => const Center(
        child: Padding(
          padding: EdgeInsets.all(24),
          child: Text('Ibadah module is enabled. Add optional practices here.'),
        ),
      );
}
