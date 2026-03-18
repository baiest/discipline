import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/theme/app_typography.dart';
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
          await ref.read(statsProvider.future).catchError((_) {});
        },
        child: reportAsync.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (error, stack) => Center(child: Text('Error: $error')),
        data: (report) {
          return ListView(
            padding: const EdgeInsets.all(16),
            children: [
              // Overall progress ring
              Center(
                child: Column(
                  children: [
                    SizedBox(
                      width: 200,
                      height: 200,
                      child: ProgressRing(
                        percent: report.overallProgress,
                        trackColor:
                            Theme.of(context).colorScheme.primaryContainer,
                        fillColor: Theme.of(context).colorScheme.primary,
                      ),
                    ),
                    const SizedBox(height: 16),
                    Text(
                      '${(report.overallProgress * 100).toStringAsFixed(0)}%',
                      style: AppTypography.display,
                    ),
                    Text(
                      'Overall Progress',
                      style: Theme.of(context).textTheme.bodyMedium,
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 32),

              // Key stats
              Row(
                children: [
                  Expanded(
                    child: StatCard(
                      label: 'Points',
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
              const SizedBox(height: 20),

              // Habit breakdown
              Text(
                'Habit Breakdown',
                style: AppTypography.headingLarge,
              ),
              const SizedBox(height: 12),
              _HabitProgressTile(
                label: 'Hydration',
                percentage: report.hydrationPercentage,
                icon: Icons.water_drop_outlined,
              ),
              const SizedBox(height: 12),
              _HabitProgressTile(
                label: 'Exercise',
                percentage: report.exercisePercentage,
                icon: Icons.fitness_center_outlined,
              ),
              const SizedBox(height: 12),
              _HabitProgressTile(
                label: 'Pomodoro',
                percentage: report.pomodoroPercentage,
                icon: Icons.schedule_outlined,
              ),
              const SizedBox(height: 20),
            ],
          );
        },
      ),
      ),
    );
  }
}

class _HabitProgressTile extends StatelessWidget {
  final String label;
  final double percentage;
  final IconData icon;

  const _HabitProgressTile({
    required this.label,
    required this.percentage,
    required this.icon,
  });

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(icon),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(label, style: AppTypography.headingMedium),
                ),
                Text(
                  '${(percentage * 100).toStringAsFixed(0)}%',
                  style: Theme.of(context).textTheme.bodyMedium,
                ),
              ],
            ),
            const SizedBox(height: 12),
            LinearProgressIndicator(
              value: percentage,
              minHeight: 8,
              borderRadius: BorderRadius.circular(4),
            ),
          ],
        ),
      ),
    );
  }
}
