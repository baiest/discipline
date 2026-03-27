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
        private const val TAG = "NotificationReader"
        const val ACTION_STOP_SPEAKING = "com.discipline.discipline.STOP_SPEAKING"
    }

    private lateinit var player: TtsPlayer

    private val stopReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            if (intent?.action == ACTION_STOP_SPEAKING) player.stop()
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

        val cleanText = text.removePrefix(TtsConstants.BOT_MARKER)
        val message   = if (!title.isNullOrBlank()) "$title. $cleanText" else cleanText

        Log.d(TAG, "Queuing: $message")
        player.enqueue(message)
    }

    // ── Helpers ───────────────────────────────────────────────────────────────

    private fun registerStopReceiver() {
        val filter = IntentFilter(ACTION_STOP_SPEAKING)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            registerReceiver(stopReceiver, filter, RECEIVER_NOT_EXPORTED)
        } else {
            @Suppress("UnspecifiedRegisterReceiverFlag")
            registerReceiver(stopReceiver, filter)
        }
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

        val stopIntent = PendingIntent.getBroadcast(
            this, 0,
            Intent(ACTION_STOP_SPEAKING),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )

        val notification = NotificationCompat.Builder(this, TtsConstants.FG_CHANNEL_ID)
            .setContentTitle("Notification Reader active")
            .setContentText("Listening for notifications to read aloud")
            .setSmallIcon(android.R.drawable.ic_btn_speak_now)
            .setPriority(NotificationCompat.PRIORITY_MIN)
            .setSilent(true)
            .setOngoing(true)
            .addAction(android.R.drawable.ic_lock_silent_mode, "Silence", stopIntent)
            .build()

        startForeground(TtsConstants.FG_NOTIFICATION_ID, notification)
    }
}
