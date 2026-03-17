class HydrationHabit {
  final int currentGlasses;
  final int goalGlasses;
  final DateTime lastUpdated;

  HydrationHabit({
    required this.currentGlasses,
    required this.goalGlasses,
    required this.lastUpdated,
  });

  double get progress => goalGlasses > 0 ? currentGlasses / goalGlasses : 0;

  bool get isCompleted => currentGlasses >= goalGlasses;

  HydrationHabit copyWith({
    int? currentGlasses,
    int? goalGlasses,
    DateTime? lastUpdated,
  }) {
    return HydrationHabit(
      currentGlasses: currentGlasses ?? this.currentGlasses,
      goalGlasses: goalGlasses ?? this.goalGlasses,
      lastUpdated: lastUpdated ?? this.lastUpdated,
    );
  }
}
