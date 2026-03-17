import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

class BottomNavBar extends StatelessWidget {
  final String currentLocation;

  const BottomNavBar({
    super.key,
    required this.currentLocation,
  });

  bool _isActive(String path) {
    return currentLocation.startsWith(path);
  }

  @override
  Widget build(BuildContext context) {
    final primary = Theme.of(context).colorScheme.primary;

    return NavigationBar(
      selectedIndex: _getSelectedIndex(),
      indicatorColor: primary,
      indicatorShape: const CircleBorder(),
      onDestinationSelected: (index) {
        final paths = ['/home', '/habits', '/stats', '/settings'];
        context.go(paths[index]);
      },
      destinations: [
        NavigationDestination(
          icon: const Icon(Icons.home_outlined),
          selectedIcon: Icon(Icons.home, color: Colors.white),
          label: 'Home',
        ),
        NavigationDestination(
          icon: const Icon(Icons.favorite_outline),
          selectedIcon: Icon(Icons.favorite, color: Colors.white),
          label: 'Habits',
        ),
        NavigationDestination(
          icon: const Icon(Icons.bar_chart_outlined),
          selectedIcon: Icon(Icons.bar_chart, color: Colors.white),
          label: 'Stats',
        ),
        NavigationDestination(
          icon: const Icon(Icons.settings_outlined),
          selectedIcon: Icon(Icons.settings, color: Colors.white),
          label: 'Settings',
        ),
      ],
    );
  }

  int _getSelectedIndex() {
    if (_isActive('/home')) return 0;
    if (_isActive('/habits')) return 1;
    if (_isActive('/stats')) return 2;
    if (_isActive('/settings')) return 3;
    return 0;
  }
}
