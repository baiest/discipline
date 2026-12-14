package com.baiest.discipline.reminders

import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import android.util.Log
import androidx.core.app.ServiceCompat
import androidx.core.content.ContextCompat
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch
import org.koin.core.component.KoinComponent
import org.koin.core.component.inject

/**
 * Speaks reminders while the app is in the background (phone asleep). Recent Android versions mute
 * audio from background apps, so a plain broadcast receiver can't be heard: this short-lived
 * foreground service holds a "speaking" notification for the few seconds the voice plays, then stops.
 * Started from the exact-alarm receiver, which Android allows to start foreground services.
 */
class SpeechService : Service(), KoinComponent {
    private val speaker: Speaker by inject()
    private val notifier: Notifier by inject()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private var last: Job? = null

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val type = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK else 0
        ServiceCompat.startForeground(this, Notifier.SPEAKING_ID, notifier.speaking(), type)
        val lines = intent?.getStringArrayListExtra(EXTRA_LINES).orEmpty()
        val previous = last
        last = scope.launch {
            previous?.join() // one announcement after another, never on top of each other
            runCatching { speaker.say(lines, force = true) }.onFailure { Log.w(TAG, "speech failed", it) }
            stopSelf(startId) // only stops once the latest request is done
        }
        return START_NOT_STICKY
    }

    override fun onDestroy() {
        scope.cancel()
        super.onDestroy()
    }

    companion object {
        private const val TAG = "SpeechService"
        private const val EXTRA_LINES = "lines"

        /** Returns false when Android refuses to start it (then the caller speaks inline). */
        fun start(context: Context, lines: List<String>): Boolean = try {
            ContextCompat.startForegroundService(
                context,
                Intent(context, SpeechService::class.java).putStringArrayListExtra(EXTRA_LINES, ArrayList(lines)),
            )
            true
        } catch (e: Exception) {
            Log.w(TAG, "could not start speech service", e)
            false
        }
    }
}
