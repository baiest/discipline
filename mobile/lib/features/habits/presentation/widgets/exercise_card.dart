import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/features/habits/providers/exercise_provider.dart';
import 'package:discipline/shared/widgets/habit_card.dart';

class ExerciseCard extends ConsumerWidget {
  const ExerciseCard({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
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
        final subtitle = exercise.isCompleted
            ? '${exercise.goalMinutes} min — done today ✓'
            : '${exercise.durationMinutes}/${exercise.goalMinutes} min${exercise.isActive ? ' — active' : ''}';
        return HabitCard(
          icon: Icons.fitness_center_outlined,
          title: 'Exercise',
          subtitle: subtitle,
          actionWidget: exercise.isCompleted
              ? const SizedBox.shrink()
              : ElevatedButton(
                  onPressed: () {
                    if (exercise.isActive) {
                      ref.read(exerciseProvider.notifier).completeSession();
                    } else {
                      ref.read(exerciseProvider.notifier).startSession();
                    }
                  },
                  child: Text(exercise.isActive ? 'Done' : 'Start'),
                ),
        );
      },
    );
  }
}
