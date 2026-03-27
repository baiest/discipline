import 'package:flutter/material.dart';
import 'package:discipline/core/theme/app_typography.dart';

/// A prominent timer display used by Pomodoro and Exercise cards.
///
/// Shows elapsed or remaining time as MM:SS with a progress arc,
/// a phase label, and optional pause/resume controls.
class SessionTimerWidget extends StatelessWidget {
  /// Seconds elapsed in the current phase.
  final int elapsedSeconds;

  /// Total seconds for the current phase (used to draw arc progress).
  final int totalSeconds;

  /// Label shown below the timer, e.g. "Focus", "Short Break", "Exercise".
  final String phaseLabel;

  final bool isPaused;
  final VoidCallback? onPause;
  final VoidCallback? onResume;

  const SessionTimerWidget({
    super.key,
    required this.elapsedSeconds,
    required this.totalSeconds,
    required this.phaseLabel,
    this.isPaused = false,
    this.onPause,
    this.onResume,
  });

  @override
  Widget build(BuildContext context) {
    final remaining = (totalSeconds - elapsedSeconds).clamp(0, totalSeconds);
    final mm = (remaining ~/ 60).toString().padLeft(2, '0');
    final ss = (remaining % 60).toString().padLeft(2, '0');
    final progress = totalSeconds > 0
        ? (elapsedSeconds / totalSeconds).clamp(0.0, 1.0)
        : 0.0;
    final colorScheme = Theme.of(context).colorScheme;

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        SizedBox(
          width: 120,
          height: 120,
          child: Stack(
            alignment: Alignment.center,
            children: [
              CircularProgressIndicator(
                value: progress,
                strokeWidth: 8,
                backgroundColor: colorScheme.primaryContainer,
                color: colorScheme.primary,
              ),
              Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    '$mm:$ss',
                    style: AppTypography.display.copyWith(
                      fontSize: 28,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                  Text(
                    phaseLabel,
                    style: AppTypography.caption.copyWith(
                      color: colorScheme.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
        if (onPause != null || onResume != null) ...[
          const SizedBox(height: 8),
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              if (isPaused)
                IconButton.filled(
                  icon: const Icon(Icons.play_arrow),
                  onPressed: onResume,
                  tooltip: 'Resume',
                )
              else
                IconButton.filled(
                  icon: const Icon(Icons.pause),
                  onPressed: onPause,
                  tooltip: 'Pause',
                ),
            ],
          ),
        ],
      ],
    );
  }
}
