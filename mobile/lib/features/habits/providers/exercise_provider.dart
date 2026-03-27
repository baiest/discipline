import 'dart:async';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/api/api_client.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';
import 'package:discipline/features/habits/domain/exercise_habit.dart';

final exerciseProvider =
    AsyncNotifierProvider<ExerciseNotifier, ExerciseHabit>(
  ExerciseNotifier.new,
);

class ExerciseNotifier extends AsyncNotifier<ExerciseHabit> {
  Timer? _timer;
  ApiClient get _api => ref.read(apiClientProvider);

  @override
  Future<ExerciseHabit> build() async {
    ref.onDispose(() => _timer?.cancel());
    return _fetch();
  }

  Future<ExerciseHabit> _fetch() async {
    final result = await _api.getHabits();
    final data = result['data'] as Map<String, dynamic>;
    final exercise = data['exercise'] as Map<String, dynamic>?;
    final goalMinutes = exercise?['duration_minutes'] as int? ?? 0;

    // Check if completed today using last_completed_at from backend.
    final lastCompletedRaw = exercise?['last_completed_at'] as String?;
    final completedToday = lastCompletedRaw != null &&
        DateTime.tryParse(lastCompletedRaw)
                ?.toLocal()
                .difference(DateTime.now())
                .inDays
                .abs() ==
            0;

    return ExerciseHabit(
      durationMinutes: completedToday ? goalMinutes : 0,
      goalMinutes: goalMinutes,
      isActive: false,
      isCompleted: completedToday,
      lastUpdated: DateTime.now(),
    );
  }

  Future<void> startSession() async {
    final current = state.value;
    if (current == null) return;
    state = AsyncValue.data(current.copyWith(isActive: true, elapsedSeconds: 0));
    _startTimer();
  }

  void _startTimer() {
    _timer?.cancel();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      final current = state.value;
      if (current == null || !current.isActive) return;
      state = AsyncValue.data(current.copyWith(
        elapsedSeconds: current.elapsedSeconds + 1,
      ));
    });
  }

  void pause() => _timer?.cancel();

  void resume() {
    if (state.value?.isActive == true) _startTimer();
  }

  Future<void> completeSession() async {
    _timer?.cancel();
    final current = state.value;
    if (current == null) return;
    await _api.getHabits(); // notify backend (no dedicated complete endpoint yet)
    state = AsyncValue.data(current.copyWith(
      isActive: false,
      isCompleted: true,
      durationMinutes: current.goalMinutes,
    ));
  }
}
