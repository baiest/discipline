import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/theme/app_typography.dart';
import 'package:discipline/features/habits/domain/pomodoro_habit.dart';
import 'package:discipline/features/habits/providers/pomodoro_provider.dart';
import 'package:discipline/shared/widgets/habit_card.dart';
import 'package:discipline/shared/widgets/session_timer_widget.dart';

class PomodoroCard extends ConsumerStatefulWidget {
  const PomodoroCard({super.key});

  @override
  ConsumerState<PomodoroCard> createState() => _PomodoroCardState();
}

class _PomodoroCardState extends ConsumerState<PomodoroCard> {
  bool _isPaused = false;

  @override
  Widget build(BuildContext context) {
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
        final isRunning = pomodoro.elapsedSeconds > 0 && !pomodoro.isCompleted;

        if (isRunning) {
          return _PomodoroTimerCard(
            pomodoro: pomodoro,
            isPaused: _isPaused,
            onPause: () {
              setState(() => _isPaused = true);
              ref.read(pomodoroProvider.notifier).pause();
            },
            onResume: () {
              setState(() => _isPaused = false);
              ref.read(pomodoroProvider.notifier).resume();
            },
          );
        }

        final phaseLabel = _phaseName(pomodoro.phase);
        final subtitle = pomodoro.isCompleted
            ? '${pomodoro.total} sessions done today!'
            : '${pomodoro.current}/${pomodoro.total} sessions today · $phaseLabel';

        return HabitCard(
          icon: Icons.schedule_outlined,
          title: 'Pomodoro',
          subtitle: subtitle,
          isCompleted: pomodoro.isCompleted,
          actionWidget: pomodoro.isCompleted
              ? const SizedBox.shrink()
              : ElevatedButton(
                  onPressed: () {
                    setState(() => _isPaused = false);
                    ref.read(pomodoroProvider.notifier).startSession();
                  },
                  child: const Text('Start'),
                ),
        );
      },
    );
  }
}

class _PomodoroTimerCard extends StatelessWidget {
  final PomodoroHabit pomodoro;
  final bool isPaused;
  final VoidCallback onPause;
  final VoidCallback onResume;

  const _PomodoroTimerCard({
    required this.pomodoro,
    required this.isPaused,
    required this.onPause,
    required this.onResume,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            Row(
              children: [
                Icon(Icons.schedule_outlined, color: colorScheme.primary),
                const SizedBox(width: 8),
                Text('Pomodoro', style: AppTypography.headingMedium),
                const Spacer(),
                Text(
                  '${pomodoro.current}/${pomodoro.total} today',
                  style: AppTypography.bodySmall.copyWith(
                    color: colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            SessionTimerWidget(
              elapsedSeconds: pomodoro.elapsedSeconds,
              totalSeconds: _totalSecondsForPhase(pomodoro.phase),
              phaseLabel: _phaseName(pomodoro.phase),
              isPaused: isPaused,
              onPause: onPause,
              onResume: onResume,
            ),
          ],
        ),
      ),
    );
  }
}

String _phaseName(PomodoroPhase phase) {
  switch (phase) {
    case PomodoroPhase.shortBreak:
      return 'Short Break';
    case PomodoroPhase.longBreak:
      return 'Long Break';
    case PomodoroPhase.focus:
      return 'Focus';
  }
}

int _totalSecondsForPhase(PomodoroPhase phase) {
  switch (phase) {
    case PomodoroPhase.shortBreak:
      return 5 * 60;
    case PomodoroPhase.longBreak:
      return 15 * 60;
    case PomodoroPhase.focus:
      return 25 * 60;
  }
}
