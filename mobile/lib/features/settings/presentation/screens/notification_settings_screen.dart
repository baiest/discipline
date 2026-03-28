import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/notification_reader/notification_reader_service.dart';
import 'package:discipline/features/settings/providers/mute_provider.dart';

class NotificationSettingsScreen extends ConsumerStatefulWidget {
  const NotificationSettingsScreen({super.key});

  @override
  ConsumerState<NotificationSettingsScreen> createState() =>
      _NotificationSettingsScreenState();
}

class _NotificationSettingsScreenState
    extends ConsumerState<NotificationSettingsScreen> with WidgetsBindingObserver {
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
    final allGranted = _listenerEnabled && !_batteryOptimized;
    final scheme = Theme.of(context).colorScheme;
    final muteState = ref.watch(muteProvider);
    final isMuted = muteState.value ?? false;

    return Scaffold(
      appBar: AppBar(title: const Text('Notification Reader')),
      body: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const SizedBox(height: 16),
            Icon(
              isMuted
                  ? Icons.volume_mute_rounded
                  : allGranted
                      ? Icons.volume_up_rounded
                      : Icons.volume_off_rounded,
              size: 64,
              color: isMuted
                  ? scheme.onSurfaceVariant
                  : allGranted
                      ? Colors.green
                      : scheme.onSurfaceVariant,
            ),
            const SizedBox(height: 16),
            Text(
              isMuted
                  ? 'Muted'
                  : allGranted
                      ? 'Everything is set up'
                      : 'Setup required',
              style: Theme.of(context).textTheme.headlineSmall,
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 32),

            // Mute toggle
            Card(
              child: SwitchListTile(
                secondary: Icon(
                  isMuted ? Icons.volume_off_rounded : Icons.volume_up_rounded,
                ),
                title: const Text('Read notifications aloud'),
                subtitle: Text(isMuted ? 'Muted' : 'Active'),
                value: !isMuted,
                onChanged: allGranted || isMuted
                    ? (_) => ref.read(muteProvider.notifier).toggle()
                    : null,
              ),
            ),
            const SizedBox(height: 24),

            // Step 1 — Notification access
            _StepTile(
              step: '1',
              title: 'Notification access',
              subtitle: 'Allows the app to read notifications',
              done: _listenerEnabled,
              onTap: _listenerEnabled
                  ? null
                  : NotificationReaderService.openSettings,
            ),
            const SizedBox(height: 12),

            // Step 2 — Battery optimization
            _StepTile(
              step: '2',
              title: 'Disable battery optimization',
              subtitle: 'Required to speak when the screen is off',
              done: !_batteryOptimized,
              onTap: !_batteryOptimized
                  ? null
                  : NotificationReaderService.requestBatteryOptimizationExemption,
            ),
          ],
        ),
      ),
    );
  }
}

class _StepTile extends StatelessWidget {
  final String step;
  final String title;
  final String subtitle;
  final bool done;
  final VoidCallback? onTap;

  const _StepTile({
    required this.step,
    required this.title,
    required this.subtitle,
    required this.done,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;

    return Card(
      child: ListTile(
        leading: CircleAvatar(
          backgroundColor: done ? Colors.green : scheme.primaryContainer,
          child: done
              ? const Icon(Icons.check, color: Colors.white, size: 18)
              : Text(step,
                  style: TextStyle(
                      color: scheme.onPrimaryContainer,
                      fontWeight: FontWeight.bold)),
        ),
        title: Text(title),
        subtitle: Text(subtitle),
        trailing: done
            ? const Icon(Icons.check_circle, color: Colors.green)
            : FilledButton(
                onPressed: onTap,
                style: FilledButton.styleFrom(
                    padding: const EdgeInsets.symmetric(
                        horizontal: 12, vertical: 8)),
                child: const Text('Fix'),
              ),
      ),
    );
  }
}
