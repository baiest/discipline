package com.discipline.discipline

import android.content.Intent
import android.net.Uri
import android.os.PowerManager
import android.provider.Settings
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {

    companion object {
        private const val CHANNEL                           = "com.discipline.discipline/notification_reader"
        private const val METHOD_IS_ENABLED                 = "isEnabled"
        private const val METHOD_IS_BATTERY_OPTIMIZED       = "isBatteryOptimized"
        private const val METHOD_REQUEST_BATTERY_EXEMPTION  = "requestBatteryOptimizationExemption"
        private const val METHOD_STOP_SPEAKING              = "stopSpeaking"
        private const val METHOD_OPEN_SETTINGS              = "openSettings"
        private const val SECURE_NOTIFICATION_LISTENERS     = "enabled_notification_listeners"
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, CHANNEL)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    METHOD_IS_ENABLED        -> result.success(isNotificationListenerEnabled())
                    METHOD_IS_BATTERY_OPTIMIZED -> result.success(isBatteryOptimized())
                    METHOD_REQUEST_BATTERY_EXEMPTION -> {
                        startActivity(
                            Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS)
                                .setData(Uri.parse("package:$packageName"))
                        )
                        result.success(null)
                    }
                    METHOD_STOP_SPEAKING -> {
                        sendBroadcast(Intent(NotificationReaderService.ACTION_STOP_SPEAKING))
                        result.success(null)
                    }
                    METHOD_OPEN_SETTINGS -> {
                        startActivity(
                            Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS)
                                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                        )
                        result.success(null)
                    }
                    else -> result.notImplemented()
                }
            }
    }

    private fun isNotificationListenerEnabled(): Boolean {
        val flat = Settings.Secure.getString(contentResolver, SECURE_NOTIFICATION_LISTENERS)
            ?: return false
        return flat.contains(packageName)
    }

    private fun isBatteryOptimized(): Boolean {
        val pm = getSystemService(POWER_SERVICE) as PowerManager
        return !pm.isIgnoringBatteryOptimizations(packageName)
    }
}
