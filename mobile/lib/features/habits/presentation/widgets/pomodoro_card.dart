import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/features/habits/providers/pomodoro_provider.dart';
import 'package:discipline/shared/widgets/habit_card.dart';

class PomodoroCard extends ConsumerWidget {
  const PomodoroCard({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final pomodoroAsync = ref.watch(pomodoroProvider);

    return pomodoroAsync.when(
      loading: () => const HabitCard(
        icon: Icons.schedule_outlined,
        title: 'Pomodoro',
        subtitle: 'Loading...',
        actionWidget: SizedBox(
          width: 20,
          height: 20,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      ),
      error: (e, _) => HabitCard(
        icon: Icons.schedule_outlined,
        title: 'Pomodoro',
        subtitle: 'Error loading',
        actionWidget: IconButton(
          icon: const Icon(Icons.refresh),
          onPressed: () => ref.invalidate(pomodoroProvider),
        ),
      ),
      data: (pomodoro) {
        final phaseLabel = pomodoro.phase.toString().split('.').last;
        final minutes = pomodoro.elapsedSeconds ~/ 60;
        final seconds = pomodoro.elapsedSeconds % 60;

        return HabitCard(
          icon: Icons.schedule_outlined,
          title: 'Pomodoro',
          subtitle:
              '${pomodoro.current}/${pomodoro.total} - $phaseLabel ($minutes:${seconds.toString().padLeft(2, '0')})',
          isCompleted: pomodoro.isCompleted,
          actionWidget: ElevatedButton(
            onPressed: pomodoro.isCompleted
                ? null
                : () => ref.read(pomodoroProvider.notifier).startSession(),
            child: const Text('Start'),
          ),
        );
      },
    );
  }
}
