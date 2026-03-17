class Report {
  final int totalPoints;
  final int pointsToday;
  final int streak;
  final int completedToday;
  final int totalToday;
  final double hydrationPercentage;
  final double exercisePercentage;
  final double pomodoroPercentage;

  Report({
    required this.totalPoints,
    required this.pointsToday,
    required this.streak,
    required this.completedToday,
    required this.totalToday,
    required this.hydrationPercentage,
    required this.exercisePercentage,
    required this.pomodoroPercentage,
  });

  double get overallProgress {
    final avg = (hydrationPercentage + exercisePercentage + pomodoroPercentage) / 3;
    return avg.clamp(0.0, 1.0);
  }
}
