import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/features/stats/domain/report.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';

final statsProvider = FutureProvider<Report>((ref) async {
  final api = ref.read(apiClientProvider);
  final result = await api.getStatsToday();
  final data = result['data'] as Map<String, dynamic>;

  final waterCurrent = data['water_glasses'] as int? ?? 0;
  final waterGoal = data['water_goal'] as int? ?? 8;

  return Report(
    totalPoints: data['total_points'] as int? ?? 0,
    pointsToday: data['points_today'] as int? ?? 0,
    streak: data['streak'] as int? ?? 0,
    completedToday: data['tasks_completed'] as int? ?? 0,
    totalToday: (data['tasks_completed'] as int? ?? 0) +
        (data['tasks_pending'] as int? ?? 0),
    tasksOverdue: data['tasks_overdue'] as int? ?? 0,
    hydrationPercentage:
        waterGoal > 0 ? (waterCurrent / waterGoal).clamp(0.0, 1.0) : 0,
    exercisePercentage: (data['exercise_completed'] as bool? ?? false) ? 1.0 : 0.0,
    pomodoroPercentage: (() {
      final done = data['pomodoro_completed'] as int? ?? 0;
      final total = data['pomodoro_total'] as int? ?? 4;
      return total > 0 ? (done / total).clamp(0.0, 1.0) : 0.0;
    })(),
  );
});
