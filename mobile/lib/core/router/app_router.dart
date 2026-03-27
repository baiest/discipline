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
import 'package:discipline/features/settings/presentation/screens/notification_settings_screen.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';
import 'package:discipline/features/home/providers/home_provider.dart';
import 'package:discipline/features/home/providers/tasks_provider.dart';
import 'package:discipline/features/habits/providers/hydration_provider.dart';
import 'package:discipline/features/habits/providers/pomodoro_provider.dart';
import 'package:discipline/features/habits/providers/exercise_provider.dart';
import 'package:discipline/features/stats/providers/stats_provider.dart';

/// Bridges Riverpod's AuthNotifier to GoRouter's refreshListenable.
/// The router instance is created once and this notifier triggers redirect
/// re-evaluation without recreating the router (which would reset all state).
class _AuthListenable extends ChangeNotifier {
  _AuthListenable(Ref ref) {
    debugPrint('[Listenable] created, setting up ref.listen on authProvider');
    ref.listen<AuthState>(authProvider, (prev, next) {
      debugPrint('[Listenable] fired: ${prev?.status} → ${next.status}');
      if (prev?.status != next.status) {
        debugPrint('[Listenable] notifying router');
        notifyListeners();
      }
    });
  }
}

final appRouterProvider = Provider<GoRouter>((ref) {
  final listenable = _AuthListenable(ref);
  ref.onDispose(listenable.dispose);

  return GoRouter(
    initialLocation: '/splash',
    refreshListenable: listenable,
    redirect: (context, state) {
      final auth = ref.read(authProvider);
      final path = _resolvePath(state);
      debugPrint('[Router] redirect — path=$path status=${auth.status}');

      // Still loading — keep splash, redirect everything else to splash
      if (auth.status == AuthStatus.unknown) {
        return path == '/splash' ? null : '/splash';
      }

      // Auth resolved — splash must always redirect away
      if (path == '/splash') {
        return auth.status == AuthStatus.authenticated ? '/home' : '/login';
      }

      final isAuth = auth.status == AuthStatus.authenticated;
      final isPublicRoute = path == '/login' ||
          path == '/register' ||
          path == '/notification-settings';

      if (!isAuth && !isPublicRoute) return '/login';
      if (isAuth && isPublicRoute) return '/home';
      return null;
    },
    routes: [
      GoRoute(
        path: '/splash',
        builder: (_, __) => const _SplashScreen(),
      ),
      GoRoute(
        path: '/login',
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: '/notification-settings',
        builder: (_, __) => const NotificationSettingsScreen(),
      ),
      GoRoute(
        path: '/register',
        builder: (context, state) {
          final token = state.uri.queryParameters['token'];
          return RegisterScreen(telegramToken: token);
        },
      ),
      // Deep link fallback: discipline://register (host=register, path=/)
      GoRoute(
        path: 'register',
        builder: (context, state) {
          final token = state.uri.queryParameters['token'];
          return RegisterScreen(telegramToken: token);
        },
      ),
      ShellRoute(
        builder: (context, state, child) =>
            _SwipeShell(currentLocation: state.uri.path),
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
    errorBuilder: (context, state) => Scaffold(
      body: Center(
        child: Text('Route not found: ${state.uri}'),
      ),
    ),
  );
});

String _resolvePath(GoRouterState state) {
  final path = state.uri.path;
  if ((path == '/' || path.isEmpty) && state.uri.host.isNotEmpty) {
    return '/${state.uri.host}';
  }
  return path;
}

class _SplashScreen extends ConsumerStatefulWidget {
  const _SplashScreen();

  @override
  ConsumerState<_SplashScreen> createState() => _SplashScreenState();
}

class _SplashScreenState extends ConsumerState<_SplashScreen> {
  @override
  void initState() {
    super.initState();
    // Hard fallback: if auth never resolves, go to login after 16s
    Future.delayed(const Duration(seconds: 16), () {
      if (mounted) context.go('/login');
    });
  }

  void _navigate(AuthStatus status) {
    if (!mounted) return;
    debugPrint('[Splash] navigating for status=$status');
    context.go(status == AuthStatus.authenticated ? '/home' : '/login');
  }

  @override
  Widget build(BuildContext context) {
    ref.listen<AuthState>(authProvider, (prev, next) {
      debugPrint('[Splash] ref.listen fired: ${prev?.status} → ${next.status}');
      if (next.status != AuthStatus.unknown) _navigate(next.status);
    });
    return const Scaffold(
      body: Center(child: CircularProgressIndicator()),
    );
  }
}

class _SwipeShell extends ConsumerStatefulWidget {
  final String currentLocation;
  const _SwipeShell({required this.currentLocation});

  @override
  ConsumerState<_SwipeShell> createState() => _SwipeShellState();
}

class _SwipeShellState extends ConsumerState<_SwipeShell> {
  static const _paths = ['/home', '/habits', '/stats', '/settings'];
  static const _screens = [
    HomeScreen(),
    HabitsScreen(),
    StatsScreen(),
    SettingsScreen(),
  ];

  late final PageController _pageController;

  int get _indexForLocation {
    final i = _paths.indexWhere((p) => widget.currentLocation.startsWith(p));
    return i == -1 ? 0 : i;
  }

  @override
  void initState() {
    super.initState();
    _pageController = PageController(initialPage: _indexForLocation);
  }

  @override
  void didUpdateWidget(_SwipeShell old) {
    super.didUpdateWidget(old);
    if (old.currentLocation != widget.currentLocation) {
      final target = _indexForLocation;
      if (_pageController.hasClients &&
          _pageController.page?.round() != target) {
        _pageController.animateToPage(
          target,
          duration: const Duration(milliseconds: 300),
          curve: Curves.easeInOut,
        );
      }
    }
  }

  void _refreshProvidersForTab(int index) {
    switch (index) {
      case 0: // Home
        ref.invalidate(homeStatsProvider);
        ref.invalidate(pendingTasksProvider);
        break;
      case 1: // Habits
        ref.invalidate(hydrationProvider);
        ref.invalidate(pomodoroProvider);
        ref.invalidate(exerciseProvider);
        break;
      case 2: // Stats
        ref.invalidate(statsProvider);
        break;
    }
  }

  @override
  void dispose() {
    _pageController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: SafeArea(
        child: PageView(
          controller: _pageController,
          onPageChanged: (i) {
            context.go(_paths[i]);
            _refreshProvidersForTab(i);
          },
          children: _screens,
        ),
      ),
      bottomNavigationBar: BottomNavBar(
        currentLocation: widget.currentLocation,
      ),
    );
  }
}
