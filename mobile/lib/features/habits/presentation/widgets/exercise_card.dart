import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/theme/app_typography.dart';
import 'package:discipline/features/habits/providers/exercise_provider.dart';
import 'package:discipline/shared/widgets/habit_card.dart';
import 'package:discipline/shared/widgets/session_timer_widget.dart';

class ExerciseCard extends ConsumerStatefulWidget {
  const ExerciseCard({super.key});

  @override
  ConsumerState<ExerciseCard> createState() => _ExerciseCardState();
}

class _ExerciseCardState extends ConsumerState<ExerciseCard> {
  bool _isPaused = false;

  @override
  Widget build(BuildContext context) {
    final exerciseAsync = ref.watch(exerciseProvider);

    return exerciseAsync.when(
      loading: () => const HabitCard(
        icon: Icons.fitness_center_outlined,
        title: 'Exercise',
        subtitle: 'Loading...',
        actionWidget: SizedBox(
          width: 20,
          height: 20,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      ),
      error: (e, _) => HabitCard(
        icon: Icons.fitness_center_outlined,
        title: 'Exercise',
        subtitle: 'Error loading',
        actionWidget: IconButton(
          icon: const Icon(Icons.refresh),
          onPressed: () => ref.invalidate(exerciseProvider),
        ),
      ),
      data: (exercise) {
        if (exercise.goalMinutes == 0) {
          return const HabitCard(
            icon: Icons.fitness_center_outlined,
            title: 'Exercise',
            subtitle: 'Not configured — use /exercise in the bot',
            actionWidget: SizedBox.shrink(),
          );
        }

        if (exercise.isActive) {
          return _ExerciseTimerCard(
            exercise: exercise,
            isPaused: _isPaused,
            onPause: () {
              setState(() => _isPaused = true);
              ref.read(exerciseProvider.notifier).pause();
            },
            onResume: () {
              setState(() => _isPaused = false);
              ref.read(exerciseProvider.notifier).resume();
            },
            onDone: () => ref.read(exerciseProvider.notifier).completeSession(),
          );
        }

        final subtitle = exercise.isCompleted
            ? '${exercise.goalMinutes} min — done today!'
            : 'Goal: ${exercise.goalMinutes} min';

        return HabitCard(
          icon: Icons.fitness_center_outlined,
          title: 'Exercise',
          subtitle: subtitle,
          isCompleted: exercise.isCompleted,
          actionWidget: exercise.isCompleted
              ? const SizedBox.shrink()
              : ElevatedButton(
                  onPressed: () {
                    setState(() => _isPaused = false);
                    ref.read(exerciseProvider.notifier).startSession();
                  },
                  child: const Text('Start'),
                ),
        );
      },
    );
  }
}

class _ExerciseTimerCard extends StatelessWidget {
  final dynamic exercise;
  final bool isPaused;
  final VoidCallback onPause;
  final VoidCallback onResume;
  final VoidCallback onDone;

  const _ExerciseTimerCard({
    required this.exercise,
    required this.isPaused,
    required this.onPause,
    required this.onResume,
    required this.onDone,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final goalSeconds = exercise.goalMinutes * 60;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            Row(
              children: [
                Icon(Icons.fitness_center_outlined, color: colorScheme.primary),
                const SizedBox(width: 8),
                Text('Exercise', style: AppTypography.headingMedium),
                const Spacer(),
                Text(
                  'Goal: ${exercise.goalMinutes} min',
                  style: AppTypography.bodySmall.copyWith(
                    color: colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            SessionTimerWidget(
              elapsedSeconds: exercise.elapsedSeconds,
              totalSeconds: goalSeconds,
              phaseLabel: 'Exercise',
              isPaused: isPaused,
              onPause: onPause,
              onResume: onResume,
            ),
            const SizedBox(height: 12),
            FilledButton.icon(
              icon: const Icon(Icons.check),
              label: const Text('Mark as Done'),
              onPressed: onDone,
            ),
          ],
        ),
      ),
    );
  }
}
