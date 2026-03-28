import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/notification_reader/notification_reader_service.dart';

final muteProvider = AsyncNotifierProvider<MuteNotifier, bool>(
  MuteNotifier.new,
);

class MuteNotifier extends AsyncNotifier<bool> {
  @override
  Future<bool> build() => NotificationReaderService.getMuted();

  Future<void> toggle() async {
    final current = state.value ?? false;
    final next = !current;
    state = AsyncData(next);
    await NotificationReaderService.setMuted(next);
  }
}
