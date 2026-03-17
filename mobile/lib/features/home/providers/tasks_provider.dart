import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/api/api_client.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';
import 'package:discipline/features/home/domain/pending_task.dart';

final pendingTasksProvider =
    AsyncNotifierProvider<PendingTasksNotifier, List<PendingTask>>(
  PendingTasksNotifier.new,
);

class PendingTasksNotifier extends AsyncNotifier<List<PendingTask>> {
  ApiClient get _api => ref.read(apiClientProvider);

  @override
  Future<List<PendingTask>> build() async {
    return _fetchTasks();
  }

  Future<List<PendingTask>> _fetchTasks() async {
    final result = await _api.getTasks();
    final list = result['data'] as List<dynamic>;
    final now = DateTime.now();
    return list.map((json) {
      final map = json as Map<String, dynamic>;
      DateTime? dueAt;
      if (map['due_at'] != null) {
        dueAt = DateTime.tryParse(map['due_at'] as String)?.toLocal();
      }
      return PendingTask(
        id: map['id'] as int,
        title: map['title'] as String,
        points: map['points'] as int,
        dueAt: dueAt,
        recurrence: map['recurrence'] as String?,
        isOverdue: dueAt != null && dueAt.isBefore(now),
      );
    }).toList();
  }

  Future<void> complete(int id) async {
    await _api.completeTask(id);
    state = AsyncValue.data(
      (state.value ?? []).where((t) => t.id != id).toList(),
    );
  }

  Future<void> refresh() async {
    state = const AsyncValue.loading();
    state = await AsyncValue.guard(() => _fetchTasks());
  }
}
