import 'package:flutter/material.dart';
import 'package:discipline/core/theme/app_typography.dart';
import 'package:discipline/features/habits/presentation/widgets/hydration_card.dart';
import 'package:discipline/features/habits/presentation/widgets/exercise_card.dart';
import 'package:discipline/features/habits/presentation/widgets/pomodoro_card.dart';
import 'package:discipline/shared/widgets/app_scaffold.dart';

class HabitsScreen extends StatelessWidget {
  const HabitsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Daily Habits',
      body: ListView(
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
    );
  }
}
