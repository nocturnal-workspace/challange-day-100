import 'package:flutter_test/flutter_test.dart';
import 'package:challenge_day_100/main.dart';

void main() {
  testWidgets('dashboard renders its title', (tester) async {
    await tester.pumpWidget(const FitnessApp());

    expect(find.text('Day 100 · Daily practice'), findsOneWidget);
  });
}
