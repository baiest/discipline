import 'dart:async';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/api/api_client.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';
import 'package:discipline/features/habits/domain/pomodoro_habit.dart';

final pomodoroProvider =
    AsyncNotifierProvider<PomodoroNotifier, PomodoroHabit>(
  PomodoroNotifier.new,
);

class PomodoroNotifier extends AsyncNotifier<PomodoroHabit> {
  Timer? _timer;
  ApiClient get _api => ref.read(apiClientProvider);

  @override
  Future<PomodoroHabit> build() async {
    ref.onDispose(() => _timer?.cancel());
    return _fetch();
  }

  Future<PomodoroHabit> _fetch() async {
    final result = await _api.getActivePomodoro();
    final raw = result['data'];
    // No active session → API returns null data.
    if (raw == null) {
      return PomodoroHabit(
        current: 0,
        total: 4,
        phase: PomodoroPhase.focus,
        elapsedSeconds: 0,
        lastUpdated: DateTime.now(),
      );
    }
    final data = raw as Map<String, dynamic>;
    final phaseStr = data['phase'] as String? ?? 'focus';
    PomodoroPhase phase;
    switch (phaseStr) {
      case 'short_break':
        phase = PomodoroPhase.shortBreak;
        break;
      case 'long_break':
        phase = PomodoroPhase.longBreak;
        break;
      default:
        phase = PomodoroPhase.focus;
    }
    return PomodoroHabit(
      current: data['current_pomodoro'] as int? ?? 0,
      total: data['total_pomodoros'] as int? ?? 4,
      phase: phase,
      elapsedSeconds: 0,
      lastUpdated: DateTime.now(),
    );
  }

  Future<void> startSession({int minutes = 25}) async {
    await _api.startPomodoro(minutes: minutes);
    final current = state.value;
    if (current == null) return;

    state = AsyncValue.data(current.copyWith(
      phase: PomodoroPhase.focus,
      elapsedSeconds: 0,
    ));
    _startTimer();
  }

  void _startTimer() {
    _timer?.cancel();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      final current = state.value;
      if (current == null) return;
      if (current.elapsedSeconds < 1500) {
        state = AsyncValue.data(current.copyWith(
          elapsedSeconds: current.elapsedSeconds + 1,
        ));
      } else {
        _completePhase();
      }
    });
  }

  Future<void> _completePhase() async {
    _timer?.cancel();
    await _api.completePomodoro();
    state = await AsyncValue.guard(() => _fetch());
  }

  void pause() {
    _timer?.cancel();
  }

  void resume() {
    _startTimer();
  }
}
