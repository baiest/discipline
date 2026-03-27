import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'package:discipline/core/notifications/local_notification_service.dart';
import 'package:discipline/core/storage/token_storage.dart';
import 'package:discipline/core/ws/notification_event.dart';
import 'package:discipline/core/ws/websocket_service.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';
import 'package:discipline/features/home/providers/home_provider.dart';
import 'package:discipline/features/home/providers/tasks_provider.dart';
import 'package:discipline/features/habits/providers/hydration_provider.dart';
import 'package:discipline/features/habits/providers/exercise_provider.dart';
import 'package:discipline/features/stats/providers/stats_provider.dart';

final webSocketServiceProvider = Provider<WebSocketService>((ref) {
  final service = WebSocketService();
  ref.onDispose(service.dispose);
  return service;
});

/// Provider that manages the WebSocket connection lifecycle.
/// It connects when the user authenticates and disconnects on logout.
final webSocketConnectionProvider = Provider<void>((ref) {
  final authState = ref.watch(authProvider);
  final ws = ref.read(webSocketServiceProvider);
  final storage = ref.read(tokenStorageProvider);

  if (authState.status == AuthStatus.authenticated) {
    _connectWhenReady(ws, storage);
    _listenForEvents(ref, ws);
  } else {
    ws.disconnect();
  }
});

Future<void> _connectWhenReady(
    WebSocketService ws, TokenStorage storage) async {
  final token = await storage.accessToken;
  if (token != null && token.isNotEmpty) {
    ws.connect(token);
  }
}

StreamSubscription<NotificationEvent>? _subscription;

void _listenForEvents(Ref ref, WebSocketService ws) {
  _subscription?.cancel();
  _subscription = ws.events.listen((event) {
    _invalidateProviders(ref, event);
  });
}

void _invalidateProviders(Ref ref, NotificationEvent event) {
  debugPrint('[ws] received event: ${event.eventType}, payload: ${event.payload}');
  switch (event.eventType) {
    case 'task_reminder':
      _showTaskReminder(event.payload);
      ref.invalidate(pendingTasksProvider);
      ref.invalidate(homeStatsProvider);
      ref.invalidate(statsProvider);
    case 'nag':
    case 'task_overdue':
    case 'daily_reset':
      ref.invalidate(pendingTasksProvider);
      ref.invalidate(homeStatsProvider);
      ref.invalidate(statsProvider);
    case 'hydration_reminder':
      ref.invalidate(hydrationProvider);
    case 'exercise_reminder':
    case 'exercise_complete':
      ref.invalidate(exerciseProvider);
    case 'points_update':
      ref.invalidate(homeStatsProvider);
      ref.invalidate(statsProvider);
    case 'daily_reminder':
      ref.invalidate(pendingTasksProvider);
      ref.invalidate(homeStatsProvider);
    // pomodoro_phase: no-op for now
  }
}

void _showTaskReminder(Map<String, dynamic> payload) {
  debugPrint('[ws] showing task reminder: $payload');
  final taskId = payload['task_id'] as int?;
  final title = payload['title'] as String? ?? 'Task';
  final points = payload['points'] as int? ?? 0;
  debugPrint('[ws] showing task reminder: $taskId, $title, $points');

  if (taskId != null) {
    debugPrint('[ws] showing task reminder: $taskId, $title, $points');
    LocalNotificationService.showTaskReminder(
      taskId: taskId,
      title: title,
      points: points,
    );
  }
  debugPrint('[ws] task reminder shown');
}
