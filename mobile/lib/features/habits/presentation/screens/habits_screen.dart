import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/theme/app_typography.dart';
import 'package:discipline/features/habits/presentation/widgets/hydration_card.dart';
import 'package:discipline/features/habits/presentation/widgets/exercise_card.dart';
import 'package:discipline/features/habits/presentation/widgets/pomodoro_card.dart';
import 'package:discipline/features/habits/domain/hydration_habit.dart';
import 'package:discipline/features/habits/domain/pomodoro_habit.dart';
import 'package:discipline/features/habits/providers/hydration_provider.dart';
import 'package:discipline/features/habits/providers/pomodoro_provider.dart';
import 'package:discipline/features/habits/providers/exercise_provider.dart';
import 'package:discipline/shared/widgets/app_scaffold.dart';

class HabitsScreen extends ConsumerWidget {
  const HabitsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    Future<void> onRefresh() async {
      ref.invalidate(hydrationProvider);
      ref.invalidate(pomodoroProvider);
      ref.invalidate(exerciseProvider);
      await Future.wait([
        ref.read(hydrationProvider.future).catchError((_) => HydrationHabit(
              currentGlasses: 0,
              goalGlasses: 8,
              lastUpdated: DateTime.now(),
            )),
        ref.read(pomodoroProvider.future).catchError((_) => PomodoroHabit(
              current: 0,
              total: 4,
              phase: PomodoroPhase.focus,
              elapsedSeconds: 0,
              lastUpdated: DateTime.now(),
            )),
      ]);
    }

    return AppScaffold(
      title: 'Daily Habits',
      body: RefreshIndicator(
        onRefresh: onRefresh,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Text(
              'Your Habits',
              style: AppTypography.headingLarge,
            ),
            const SizedBox(height: 8),
            Text(
              'Complete your daily habits to earn points',
              style: Theme.of(context).textTheme.bodyMedium,
            ),
            const SizedBox(height: 20),
            const HydrationCard(),
            const SizedBox(height: 12),
            const ExerciseCard(),
            const SizedBox(height: 12),
            const PomodoroCard(),
            const SizedBox(height: 20),
            Text(
              'Keep your streak alive! 🔥',
              style: Theme.of(context).textTheme.bodySmall,
              textAlign: TextAlign.center,
            ),
          ],
        ),
      ),
    );
  }
}
