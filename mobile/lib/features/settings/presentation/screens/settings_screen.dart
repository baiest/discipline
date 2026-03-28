import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:discipline/core/notification_reader/notification_reader_service.dart';
import 'package:discipline/core/theme/app_typography.dart';
import 'package:discipline/features/settings/providers/settings_provider.dart';
import 'package:discipline/features/settings/providers/mute_provider.dart';
import 'package:discipline/features/auth/providers/auth_provider.dart';
import 'package:discipline/shared/widgets/app_scaffold.dart';

/// Tile that shows the combined setup status and links to the dedicated screen.
class _NotificationReaderTile extends ConsumerStatefulWidget {
  @override
  ConsumerState<_NotificationReaderTile> createState() =>
      _NotificationReaderTileState();
}

class _NotificationReaderTileState extends ConsumerState<_NotificationReaderTile>
    with WidgetsBindingObserver {
  bool _listenerEnabled = false;
  bool _batteryOptimized = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _refresh();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) _refresh();
  }

  Future<void> _refresh() async {
    final listener = await NotificationReaderService.isEnabled();
    final battery = await NotificationReaderService.isBatteryOptimized();
    if (mounted) {
      setState(() {
        _listenerEnabled = listener;
        _batteryOptimized = battery;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final allReady = _listenerEnabled && !_batteryOptimized;
    final isMuted = ref.watch(muteProvider).value ?? false;

    final IconData icon;
    final Color? iconColor;
    final String subtitle;

    if (!allReady) {
      icon = Icons.volume_off;
      iconColor = null;
      subtitle = 'Setup incomplete';
    } else if (isMuted) {
      icon = Icons.volume_mute;
      iconColor = Colors.orange;
      subtitle = 'Muted';
    } else {
      icon = Icons.volume_up;
      iconColor = Colors.green;
      subtitle = 'Active';
    }

    return ListTile(
      contentPadding: EdgeInsets.zero,
      leading: Icon(icon, color: iconColor),
      title: const Text('Read notifications aloud'),
      subtitle: Text(subtitle),
      trailing: const Icon(Icons.chevron_right),
      onTap: () => context.go('/notification-settings'),
    );
  }
}

class SettingsScreen extends ConsumerWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final themeMode = ref.watch(settingsProvider);
    final auth = ref.watch(authProvider);

    return AppScaffold(
      title: 'Settings',
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          // Account section
          if (auth.user != null) ...[
            Text('Account', style: AppTypography.headingLarge),
            const SizedBox(height: 16),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  children: [
                    ListTile(
                      leading: CircleAvatar(
                        backgroundColor:
                            Theme.of(context).colorScheme.primaryContainer,
                        child: Text(
                          auth.user!.firstName.isNotEmpty
                              ? auth.user!.firstName[0].toUpperCase()
                              : '?',
                          style: TextStyle(
                            color: Theme.of(context).colorScheme.primary,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                      ),
                      title: Text(
                        '${auth.user!.firstName} ${auth.user!.lastName}',
                      ),
                      subtitle: Text(auth.user!.email),
                      contentPadding: EdgeInsets.zero,
                    ),
                    const Divider(),
                    ListTile(
                      leading: const Icon(Icons.workspace_premium),
                      title: Text('Plan: ${auth.user!.plan}'),
                      contentPadding: EdgeInsets.zero,
                    ),
                    if (auth.user!.telegramId != null) ...[
                      const Divider(),
                      ListTile(
                        leading: const Icon(Icons.telegram),
                        title: const Text('Telegram linked'),
                        trailing: const Icon(
                          Icons.check_circle,
                          color: Colors.green,
                        ),
                        contentPadding: EdgeInsets.zero,
                      ),
                    ],
                  ],
                ),
              ),
            ),
            const SizedBox(height: 32),
          ],

          // Appearance
          Text('Appearance', style: AppTypography.headingLarge),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text(
                    'Dark Mode',
                    style: Theme.of(context).textTheme.bodyLarge,
                  ),
                  SegmentedButton<ThemeMode>(
                    segments: const [
                      ButtonSegment(
                        value: ThemeMode.light,
                        label: Text('Light'),
                        icon: Icon(Icons.light_mode),
                      ),
                      ButtonSegment(
                        value: ThemeMode.dark,
                        label: Text('Dark'),
                        icon: Icon(Icons.dark_mode),
                      ),
                    ],
                    selected: {themeMode},
                    onSelectionChanged: (Set<ThemeMode> newSelection) {
                      ref
                          .read(settingsProvider.notifier)
                          .setThemeMode(newSelection.first);
                    },
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 32),

          // Notifications
          Text('Notifications', style: AppTypography.headingLarge),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: _NotificationReaderTile(),
            ),
          ),
          const SizedBox(height: 32),

          // About
          Text('About', style: AppTypography.headingLarge),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                children: [
                  ListTile(
                    title: const Text('Discipline'),
                    subtitle: const Text('Version 1.0.0'),
                    contentPadding: EdgeInsets.zero,
                  ),
                  const Divider(),
                  ListTile(
                    title: const Text(
                        'A productivity app to build better habits'),
                    contentPadding: EdgeInsets.zero,
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 32),

          // Logout
          OutlinedButton.icon(
            onPressed: () async {
              final confirmed = await showDialog<bool?>(
                context: context,
                builder: (ctx) => AlertDialog(
                  title: const Text('Log out'),
                  content: const Text('Are you sure you want to log out?'),
                  actions: [
                    TextButton(
                      onPressed: () => Navigator.pop(ctx, false),
                      child: const Text('Cancel'),
                    ),
                    FilledButton(
                      onPressed: () => Navigator.pop(ctx, true),
                      child: const Text('Log out'),
                    ),
                  ],
                ),
              );
              if (confirmed != true) return;
              await ref.read(authProvider.notifier).logout();
              if (context.mounted) context.go('/login');
            },
            icon: const Icon(Icons.logout, color: Colors.red),
            label: const Text('Log out', style: TextStyle(color: Colors.red)),
            style: OutlinedButton.styleFrom(
              side: const BorderSide(color: Colors.red),
              padding: const EdgeInsets.symmetric(vertical: 14),
            ),
          ),
        ],
      ),
    );
  }
}
