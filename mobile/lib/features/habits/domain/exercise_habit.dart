class ExerciseHabit {
  final int durationMinutes;
  final int goalMinutes;
  final bool isActive;
  final bool isCompleted;
  final DateTime lastUpdated;

  ExerciseHabit({
    required this.durationMinutes,
    required this.goalMinutes,
    required this.isActive,
    required this.isCompleted,
    required this.lastUpdated,
  });

  double get progress => goalMinutes > 0 ? durationMinutes / goalMinutes : 0;

  ExerciseHabit copyWith({
    int? durationMinutes,
    int? goalMinutes,
    bool? isActive,
    bool? isCompleted,
    DateTime? lastUpdated,
  }) {
    return ExerciseHabit(
      durationMinutes: durationMinutes ?? this.durationMinutes,
      goalMinutes: goalMinutes ?? this.goalMinutes,
      isActive: isActive ?? this.isActive,
      isCompleted: isCompleted ?? this.isCompleted,
      lastUpdated: lastUpdated ?? this.lastUpdated,
    );
  }
}
