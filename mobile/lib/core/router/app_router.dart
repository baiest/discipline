import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:discipline/shared/widgets/bottom_nav_bar.dart';
import 'package:discipline/features/home/presentation/screens/home_screen.dart';
import 'package:discipline/features/habits/presentation/screens/habits_screen.dart';
import 'package:discipline/features/stats/presentation/screens/stats_screen.dart';
import 'package:discipline/features/settings/presentation/screens/settings_screen.dart';
import 'package:discipline/features/auth/presentation/screens/login_screen.dart';
import 'package:discipline/features/auth/presentation/screens/register_screen.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';

GoRouter createAppRouter(Ref ref) {
  return GoRouter(
    initialLocation: '/login',
    redirect: (context, state) {
      final auth = ref.watch(authProvider);
      final isAuth = auth.status == AuthStatus.authenticated;

      String path = state.uri.path;
      // Handle deep links: discipline:///register becomes path=/register
      // But discipline://register becomes host=register, path=/
      if ((path == '/' || path.isEmpty) && state.uri.host.isNotEmpty) {
        path = '/' + state.uri.host;
      }

      final isAuthRoute = path == '/login' || path == '/register' ||
                          path == 'login' || path == 'register';

      if (auth.status == AuthStatus.unknown) return null;
      if (!isAuth && !isAuthRoute) return '/login';
      if (isAuth && isAuthRoute) return '/home';
      return null;
    },
    routes: [
      GoRoute(
        path: '/login',
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: '/register',
        builder: (context, state) {
          final token = state.uri.queryParameters['token'];
          return RegisterScreen(telegramToken: token);
        },
      ),
      // Deep link fallback: discipline://register comes as 'register' without leading /
      GoRoute(
        path: 'register',
        builder: (context, state) {
          final token = state.uri.queryParameters['token'];
          return RegisterScreen(telegramToken: token);
        },
      ),
      ShellRoute(
        builder: (context, state, child) {
          return Scaffold(
            body: SafeArea(child: child),
            bottomNavigationBar: BottomNavBar(
              currentLocation: state.uri.path,
            ),
          );
        },
        routes: [
          GoRoute(
            path: '/home',
            builder: (context, state) => const HomeScreen(),
          ),
          GoRoute(
            path: '/habits',
            builder: (context, state) => const HabitsScreen(),
          ),
          GoRoute(
            path: '/stats',
            builder: (context, state) => const StatsScreen(),
          ),
          GoRoute(
            path: '/settings',
            builder: (context, state) => const SettingsScreen(),
          ),
        ],
      ),
    ],
    errorBuilder: (context, state) {
      print('DEBUG: URI scheme=${state.uri.scheme}, host=${state.uri.host}, path=${state.uri.path}');
      return Scaffold(
        body: Center(
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text('Route not found'),
              SizedBox(height: 20),
              Text('Scheme: ${state.uri.scheme}', textAlign: TextAlign.center),
              Text('Host: ${state.uri.host}', textAlign: TextAlign.center),
              Text('Path: ${state.uri.path}', textAlign: TextAlign.center),
              Text('Full URI: ${state.uri}', textAlign: TextAlign.center),
            ],
          ),
        ),
      );
    },
  );
}

final appRouterProvider = Provider<GoRouter>((ref) {
  return createAppRouter(ref);
});
