import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/notifications/local_notification_service.dart';
import 'package:discipline/core/router/app_router.dart';
import 'package:discipline/core/theme/app_theme.dart';
import 'package:discipline/core/ws/websocket_provider.dart';
import 'package:discipline/features/settings/providers/settings_provider.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await LocalNotificationService.init();
  runApp(
    const ProviderScope(
      child: DisciplineApp(),
    ),
  );
}

class DisciplineApp extends ConsumerWidget {
  const DisciplineApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    // Activate WebSocket connection lifecycle (connects on auth, disconnects on logout).
    ref.watch(webSocketConnectionProvider);

    final themeMode = ref.watch(settingsProvider);
    final router = ref.watch(appRouterProvider);

    return MaterialApp.router(
      title: 'Discipline',
      theme: AppTheme.lightTheme,
      darkTheme: AppTheme.darkTheme,
      themeMode: themeMode,
      routerConfig: router,
    );
  }
}
