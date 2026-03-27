import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/theme/app_typography.dart';
import 'package:discipline/features/stats/domain/report.dart';
import 'package:discipline/features/stats/providers/stats_provider.dart';
import 'package:discipline/shared/widgets/progress_ring.dart';
import 'package:discipline/shared/widgets/app_scaffold.dart';
import 'package:discipline/features/stats/presentation/widgets/stat_card.dart';

class StatsScreen extends ConsumerWidget {
  const StatsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final reportAsync = ref.watch(statsProvider);

    return AppScaffold(
      title: 'Statistics',
      body: RefreshIndicator(
        onRefresh: () async {
          ref.invalidate(statsProvider);
          await ref.read(statsProvider.future).catchError((_) => Report(
                totalPoints: 0,
                pointsToday: 0,
                streak: 0,
                completedToday: 0,
                totalToday: 0,
                hydrationPercentage: 0,
                exercisePercentage: 0,
                pomodoroPercentage: 0,
              ));
        },
        child: reportAsync.when(
          loading: () => const Center(child: CircularProgressIndicator()),
          error: (error, stack) => Center(child: Text('Error: $error')),
          data: (report) => _StatsBody(report: report),
        ),
      ),
    );
  }
}

class _StatsBody extends StatelessWidget {
  final Report report;
  const _StatsBody({required this.report});

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        // Tasks progress ring
        Center(
          child: Column(
            children: [
              SizedBox(
                width: 200,
                height: 200,
                child: ProgressRing(
                  percent: report.overallProgress,
                  trackColor: Theme.of(context).colorScheme.primaryContainer,
                  fillColor: Theme.of(context).colorScheme.primary,
                ),
              ),
              const SizedBox(height: 16),
              Text(
                '${(report.overallProgress * 100).toStringAsFixed(0)}%',
                style: AppTypography.display,
              ),
              Text(
                'Tasks completed today',
                style: Theme.of(context).textTheme.bodyMedium,
              ),
              if (report.totalToday > 0)
                Padding(
                  padding: const EdgeInsets.only(top: 4),
                  child: Text(
                    '${report.completedToday} of ${report.totalToday} done',
                    style: Theme.of(context).textTheme.bodySmall?.copyWith(
                          color: Theme.of(context).colorScheme.onSurfaceVariant,
                        ),
                  ),
                ),
            ],
          ),
        ),
        const SizedBox(height: 32),

        // Key stats row: Points + Streak
        Row(
          children: [
            Expanded(
              child: StatCard(
                label: 'Total Points',
                value: '${report.totalPoints}',
                icon: Icons.star,
                iconColor: Colors.amber,
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: StatCard(
                label: 'Streak',
                value: '${report.streak} days',
                icon: Icons.local_fire_department,
                iconColor: Colors.red,
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),

        // Points today (only if > 0)
        if (report.pointsToday > 0) ...[
          StatCard(
            label: 'Points Today',
            value: '+${report.pointsToday}',
            icon: Icons.trending_up,
            iconColor: Colors.green,
          ),
          const SizedBox(height: 20),
        ] else
          const SizedBox(height: 8),

        // Tasks section
        Text('Tasks', style: AppTypography.headingLarge),
        const SizedBox(height: 12),
        _TasksProgressTile(report: report),
        const SizedBox(height: 20),

        // Habit breakdown
        Text('Daily Habits', style: AppTypography.headingLarge),
        const SizedBox(height: 12),
        _HydrationTile(percentage: report.hydrationPercentage),
        const SizedBox(height: 12),
        _HabitDoneTile(
          label: 'Exercise',
          icon: Icons.fitness_center_outlined,
          isCompleted: report.exercisePercentage >= 1.0,
        ),
        const SizedBox(height: 12),
        _PomodoroTile(percentage: report.pomodoroPercentage),
        const SizedBox(height: 20),
      ],
    );
  }
}

class _TasksProgressTile extends StatelessWidget {
  final Report report;
  const _TasksProgressTile({required this.report});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final hasOverdue = report.tasksOverdue > 0;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.task_alt, color: colorScheme.primary),
                const SizedBox(width: 12),
                Expanded(
                  child: Text('Today', style: AppTypography.headingMedium),
                ),
                Text(
                  '${report.completedToday}/${report.totalToday}',
                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                ),
              ],
            ),
            if (report.totalToday > 0) ...[
              const SizedBox(height: 12),
              LinearProgressIndicator(
                value: report.overallProgress,
                minHeight: 10,
                borderRadius: BorderRadius.circular(5),
                backgroundColor: colorScheme.primaryContainer,
                color: colorScheme.primary,
              ),
            ],
            if (hasOverdue) ...[
              const SizedBox(height: 12),
              Row(
                children: [
                  const Icon(Icons.alarm, size: 16, color: Colors.red),
                  const SizedBox(width: 6),
                  Text(
                    '${report.tasksOverdue} overdue',
                    style: AppTypography.bodySmall.copyWith(
                      color: Colors.red,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _HydrationTile extends StatelessWidget {
  final double percentage;
  const _HydrationTile({required this.percentage});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.water_drop_outlined,
                    color: percentage >= 1.0 ? Colors.green : colorScheme.primary),
                const SizedBox(width: 12),
                Expanded(
                  child: Text('Hydration', style: AppTypography.headingMedium),
                ),
                Text(
                  '${(percentage * 100).toStringAsFixed(0)}%',
                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        color: percentage >= 1.0 ? Colors.green : null,
                        fontWeight: FontWeight.w600,
                      ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            LinearProgressIndicator(
              value: percentage,
              minHeight: 10,
              borderRadius: BorderRadius.circular(5),
              backgroundColor: colorScheme.primaryContainer,
              color: percentage >= 1.0 ? Colors.green : colorScheme.primary,
            ),
          ],
        ),
      ),
    );
  }
}

class _HabitDoneTile extends StatelessWidget {
  final String label;
  final IconData icon;
  final bool isCompleted;

  const _HabitDoneTile({
    required this.label,
    required this.icon,
    required this.isCompleted,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      color: isCompleted ? Colors.green.shade50 : null,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
        child: Row(
          children: [
            Icon(icon, color: isCompleted ? Colors.green : colorScheme.primary),
            const SizedBox(width: 12),
            Expanded(
              child: Text(label, style: AppTypography.headingMedium),
            ),
            if (isCompleted)
              const Row(
                children: [
                  Icon(Icons.check_circle, color: Colors.green, size: 20),
                  SizedBox(width: 4),
                  Text(
                    'Done',
                    style: TextStyle(
                      color: Colors.green,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              )
            else
              Text(
                'Not done',
                style: AppTypography.bodySmall.copyWith(
                  color: colorScheme.onSurfaceVariant,
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _PomodoroTile extends StatelessWidget {
  final double percentage;
  const _PomodoroTile({required this.percentage});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    // Treat each 25% as 1 session out of 4.
    final sessionsCompleted = (percentage * 4).round();
    final isFullyDone = percentage >= 1.0;

    return Card(
      color: isFullyDone ? Colors.green.shade50 : null,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
        child: Row(
          children: [
            Icon(Icons.schedule_outlined,
                color: isFullyDone ? Colors.green : colorScheme.primary),
            const SizedBox(width: 12),
            Expanded(
              child: Text('Pomodoro', style: AppTypography.headingMedium),
            ),
            if (isFullyDone)
              const Row(
                children: [
                  Icon(Icons.check_circle, color: Colors.green, size: 20),
                  SizedBox(width: 4),
                  Text(
                    'Done',
                    style: TextStyle(
                      color: Colors.green,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              )
            else
              Text(
                '$sessionsCompleted/4 sessions',
                style: AppTypography.bodySmall.copyWith(
                  color: colorScheme.onSurfaceVariant,
                ),
              ),
          ],
        ),
      ),
    );
  }
}
