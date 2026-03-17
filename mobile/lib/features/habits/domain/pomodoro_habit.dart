enum PomodoroPhase { focus, shortBreak, longBreak }

class PomodoroHabit {
  final int current;
  final int total;
  final PomodoroPhase phase;
  final int elapsedSeconds;
  final DateTime lastUpdated;

  PomodoroHabit({
    required this.current,
    required this.total,
    required this.phase,
    required this.elapsedSeconds,
    required this.lastUpdated,
  });

  double get progress => total > 0 ? current / total : 0;

  bool get isCompleted => current >= total;

  PomodoroHabit copyWith({
    int? current,
    int? total,
    PomodoroPhase? phase,
    int? elapsedSeconds,
    DateTime? lastUpdated,
  }) {
    return PomodoroHabit(
      current: current ?? this.current,
      total: total ?? this.total,
      phase: phase ?? this.phase,
      elapsedSeconds: elapsedSeconds ?? this.elapsedSeconds,
      lastUpdated: lastUpdated ?? this.lastUpdated,
    );
  }
}
