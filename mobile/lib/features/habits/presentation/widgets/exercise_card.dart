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
      data: (exercise) => HabitCard(
        icon: Icons.fitness_center_outlined,
        title: 'Exercise',
        subtitle:
            '${exercise.durationMinutes}/${exercise.goalMinutes} minutes${exercise.isActive ? ' - Active' : ''}',
        actionWidget: ElevatedButton(
          onPressed: () {
            if (exercise.isActive) {
              ref.read(exerciseProvider.notifier).completeSession();
            } else {
              ref.read(exerciseProvider.notifier).startSession();
            }
          },
          child: Text(exercise.isActive ? 'Done' : 'Start'),
        ),
      ),
    );
  }
}
