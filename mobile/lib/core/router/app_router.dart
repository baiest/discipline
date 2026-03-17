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

/// Bridges Riverpod's AuthNotifier to GoRouter's refreshListenable.
/// The router instance is created once and this notifier triggers redirect
/// re-evaluation without recreating the router (which would reset all state).
class _AuthListenable extends ChangeNotifier {
  _AuthListenable(Ref ref) {
    ref.listen<AuthState>(authProvider, (prev, next) {
      if (prev?.status != next.status) notifyListeners();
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
      // Use ref.read (not watch) — refresh is driven by listenable above.
      final auth = ref.read(authProvider);
      final path = _resolvePath(state);

      if (auth.status == AuthStatus.unknown) {
        return path == '/splash' ? null : '/splash';
      }

      final isAuth = auth.status == AuthStatus.authenticated;
      final isAuthRoute =
          path == '/login' || path == '/register' || path == '/splash';

      if (!isAuth && !isAuthRoute) return '/login';
      if (isAuth && isAuthRoute) return '/home';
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

class _SplashScreen extends StatelessWidget {
  const _SplashScreen();

  @override
  Widget build(BuildContext context) {
    return const Scaffold(
      body: Center(child: CircularProgressIndicator()),
    );
  }
}

class _SwipeShell extends StatefulWidget {
  final String currentLocation;
  const _SwipeShell({required this.currentLocation});

  @override
  State<_SwipeShell> createState() => _SwipeShellState();
}

class _SwipeShellState extends State<_SwipeShell> {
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
          onPageChanged: (i) => context.go(_paths[i]),
          children: _screens,
        ),
      ),
      bottomNavigationBar: BottomNavBar(
        currentLocation: widget.currentLocation,
      ),
    );
  }
}
