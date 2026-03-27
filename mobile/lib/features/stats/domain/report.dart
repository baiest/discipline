class Report {
  final int totalPoints;
  final int pointsToday;
  final int streak;
  final int completedToday;
  final int totalToday;
  final int tasksOverdue;
  final double hydrationPercentage;
  final double exercisePercentage;
  final double pomodoroPercentage;

  Report({
    required this.totalPoints,
    required this.pointsToday,
    required this.streak,
    required this.completedToday,
    required this.totalToday,
    this.tasksOverdue = 0,
    required this.hydrationPercentage,
    required this.exercisePercentage,
    required this.pomodoroPercentage,
  });

  /// Percentage of tasks completed today (0.0–1.0).
  double get overallProgress {
    if (totalToday == 0) return 0.0;
    return (completedToday / totalToday).clamp(0.0, 1.0);
  }
}
