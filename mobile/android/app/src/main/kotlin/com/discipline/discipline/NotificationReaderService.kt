package com.discipline.discipline

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.Build
import android.os.Bundle
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import android.util.Log
import androidx.core.app.NotificationCompat

/**
 * Listens for notifications from [TtsConstants.WATCHED_PACKAGES] and reads them aloud
 * via [TtsPlayer] (ElevenLabs TTS). Only messages prefixed with [TtsConstants.BOT_MARKER]
 * are spoken, so only bot-originated notifications are read.
 */
class NotificationReaderService : NotificationListenerService() {

    companion object {
        private const val TAG        = "NotificationReader"
        private const val PREFS_NAME = "discipline_prefs"
        private const val PREF_MUTED = "tts_muted"
        const val ACTION_STOP_SPEAKING = "com.discipline.discipline.STOP_SPEAKING"
        const val ACTION_TOGGLE_MUTE   = "com.discipline.discipline.TOGGLE_MUTE"
    }

    private lateinit var player: TtsPlayer

    private val isMuted: Boolean
        get() = getSharedPreferences(PREFS_NAME, MODE_PRIVATE)
            .getBoolean(PREF_MUTED, false)

    private val stopReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            when (intent?.action) {
                ACTION_STOP_SPEAKING -> player.stop()
                ACTION_TOGGLE_MUTE   -> {
                    // The extra carries the authoritative value written by MainActivity
                    val muted = intent.getBooleanExtra("muted", isMuted)
                    if (muted) player.stop()
                    updateForegroundNotification()
                    Log.d(TAG, "Mute set: isMuted=$muted")
                }
            }
        }
    }

    // ── Lifecycle ─────────────────────────────────────────────────────────────

    override fun onCreate() {
        super.onCreate()

        val cache    = TtsCache(this)
        val elevenlabs = ElevenLabsClient(
            apiKey  = BuildConfig.ELEVENLABS_API_KEY,
            voiceId = BuildConfig.ELEVENLABS_VOICE_ID,
            cache   = cache,
        )
        val deviceTts = DeviceTtsSynthesizer(this, cache)
        player = TtsPlayer(
            context         = this,
            primary         = elevenlabs,
            fallback        = deviceTts,
            fallbackRelease = deviceTts::release,
        )

        startForegroundNotification()
        registerStopReceiver()

        Log.d(TAG, "Service created — voiceId=${BuildConfig.ELEVENLABS_VOICE_ID} " +
            "apiKey=${if (BuildConfig.ELEVENLABS_API_KEY.isNotEmpty()) "set" else "MISSING"}")
    }

    override fun onDestroy() {
        unregisterReceiver(stopReceiver)
        player.release()
        super.onDestroy()
    }

    override fun onListenerDisconnected() {
        super.onListenerDisconnected()
        requestRebind(ComponentName(this, NotificationReaderService::class.java))
    }

    // ── Notification handling ─────────────────────────────────────────────────

    override fun onNotificationPosted(sbn: StatusBarNotification?) {
        sbn ?: return
        if (sbn.packageName !in TtsConstants.WATCHED_PACKAGES) return

        val extras: Bundle = sbn.notification?.extras ?: return
        val title  = extras.getCharSequence(Notification.EXTRA_TITLE)?.toString()
        val text   = extras.getCharSequence(Notification.EXTRA_TEXT)?.toString()

        if (text.isNullOrBlank()) return
        if (!text.startsWith(TtsConstants.BOT_MARKER)) return
        if (isMuted) return

        val cleanText = text.removePrefix(TtsConstants.BOT_MARKER)

        Log.d(TAG, "Queuing: $cleanText")
        player.enqueue(cleanText)
    }

    // ── Helpers ───────────────────────────────────────────────────────────────

    private fun registerStopReceiver() {
        val filter = IntentFilter().apply {
            addAction(ACTION_STOP_SPEAKING)
            addAction(ACTION_TOGGLE_MUTE)
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            registerReceiver(stopReceiver, filter, RECEIVER_NOT_EXPORTED)
        } else {
            @Suppress("UnspecifiedRegisterReceiverFlag")
            registerReceiver(stopReceiver, filter)
        }
    }

    private fun buildNotification(): android.app.Notification {
        val muteIntent = PendingIntent.getBroadcast(
            this, 1,
            Intent(ACTION_TOGGLE_MUTE).setPackage(packageName),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        val muteLabel = if (isMuted) "Unmute" else "Mute"
        val muteIcon  = if (isMuted) android.R.drawable.ic_lock_silent_mode_off
                        else         android.R.drawable.ic_lock_silent_mode
        val statusText = if (isMuted) "Muted — not reading notifications"
                         else         "Listening for notifications to read aloud"

        return NotificationCompat.Builder(this, TtsConstants.FG_CHANNEL_ID)
            .setContentTitle("Notification Reader active")
            .setContentText(statusText)
            .setSmallIcon(android.R.drawable.ic_btn_speak_now)
            .setPriority(NotificationCompat.PRIORITY_MIN)
            .setSilent(true)
            .setOngoing(true)
            .addAction(muteIcon, muteLabel, muteIntent)
            .build()
    }

    private fun startForegroundNotification() {
        val manager = getSystemService(NOTIFICATION_SERVICE) as NotificationManager

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val channel = NotificationChannel(
                TtsConstants.FG_CHANNEL_ID,
                "Notification Reader",
                NotificationManager.IMPORTANCE_MIN,
            ).apply {
                description = "Keeps the notification reader active in background"
                setShowBadge(false)
            }
            manager.createNotificationChannel(channel)
        }

        startForeground(TtsConstants.FG_NOTIFICATION_ID, buildNotification())
    }

    private fun updateForegroundNotification() {
        val manager = getSystemService(NOTIFICATION_SERVICE) as NotificationManager
        manager.notify(TtsConstants.FG_NOTIFICATION_ID, buildNotification())
    }
}
