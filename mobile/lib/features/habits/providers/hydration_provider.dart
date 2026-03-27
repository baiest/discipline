import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/api/api_client.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';
import 'package:discipline/features/habits/domain/hydration_habit.dart';

final hydrationProvider =
    AsyncNotifierProvider<HydrationNotifier, HydrationHabit>(
  HydrationNotifier.new,
);

class HydrationNotifier extends AsyncNotifier<HydrationHabit> {
  ApiClient get _api => ref.read(apiClientProvider);

  @override
  Future<HydrationHabit> build() async {
    return _fetch();
  }

  Future<HydrationHabit> _fetch() async {
    final result = await _api.getWaterToday();
    final data = result['data'] as Map<String, dynamic>;
    return HydrationHabit(
      currentGlasses: data['current'] as int? ?? 0,
      goalGlasses: data['goal'] as int? ?? 8,
      lastUpdated: DateTime.now(),
    );
  }

  Future<void> addGlass() async {
    final current = state.value;
    if (current == null || current.isCompleted) return;

    // Optimistic update — increment locally so UI responds immediately.
    state = AsyncValue.data(current.copyWith(
      currentGlasses: current.currentGlasses + 1,
      lastUpdated: DateTime.now(),
    ));

    try {
      final result = await _api.drinkWater();
      final data = result['data'] as Map<String, dynamic>;
      state = AsyncValue.data(HydrationHabit(
        currentGlasses: data['current'] as int,
        goalGlasses: data['goal'] as int,
        lastUpdated: DateTime.now(),
      ));
    } catch (e, st) {
      // Revert on failure.
      state = AsyncValue.data(current);
      state = AsyncValue.error(e, st);
    }
  }
}
