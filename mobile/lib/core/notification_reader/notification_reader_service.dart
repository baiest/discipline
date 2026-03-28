import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

/// Bridge to the native [NotificationReaderService].
///
/// The service runs entirely on the Android side; this class only exposes
/// the two control actions: check permission and open the system settings page.
class NotificationReaderService {
  static const _channel =
      MethodChannel('com.discipline.discipline/notification_reader');

  /// Returns true if the user has granted the Notification Listener permission.
  static Future<bool> isEnabled() async {
    try {
      final result = await _channel.invokeMethod<bool>('isEnabled');
      return result ?? false;
    } on PlatformException catch (e) {
      debugPrint('NotificationReader.isEnabled error: $e');
      return false;
    }
  }

  /// Returns true if TTS is currently muted.
  static Future<bool> getMuted() async {
    try {
      final result = await _channel.invokeMethod<bool>('getMuted');
      return result ?? false;
    } on PlatformException catch (e) {
      debugPrint('NotificationReader.getMuted error: $e');
      return false;
    }
  }

  /// Sets the mute state. Also stops any in-progress speech when muting.
  static Future<void> setMuted(bool muted) async {
    try {
      await _channel.invokeMethod<void>('setMuted', muted);
    } on PlatformException catch (e) {
      debugPrint('NotificationReader.setMuted error: $e');
    }
  }

  /// Clears the pending message queue and stops TTS immediately.
  static Future<void> stopSpeaking() async {
    try {
      await _channel.invokeMethod<void>('stopSpeaking');
    } on PlatformException catch (e) {
      debugPrint('NotificationReader.stopSpeaking error: $e');
    }
  }

  /// Returns true if the app is still subject to battery optimization
  /// (i.e. Android can restrict it when the screen is off).
  static Future<bool> isBatteryOptimized() async {
    try {
      final result = await _channel.invokeMethod<bool>('isBatteryOptimized');
      return result ?? false;
    } on PlatformException catch (e) {
      debugPrint('NotificationReader.isBatteryOptimized error: $e');
      return false;
    }
  }

  /// Opens the system dialog that lets the user exempt this app from
  /// battery optimization — required for TTS to work with screen off.
  static Future<void> requestBatteryOptimizationExemption() async {
    try {
      await _channel.invokeMethod<void>('requestBatteryOptimizationExemption');
    } on PlatformException catch (e) {
      debugPrint('NotificationReader.requestBatteryExemption error: $e');
    }
  }

  /// Opens the Android "Notification access" settings screen so the user
  /// can grant (or revoke) the permission.
  static Future<void> openSettings() async {
    try {
      await _channel.invokeMethod<void>('openSettings');
    } on PlatformException catch (e) {
      debugPrint('NotificationReader.openSettings error: $e');
    }
  }
}
