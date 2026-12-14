package com.baiest.discipline.reminders

import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.media.AudioAttributes
import android.media.AudioManager
import android.speech.tts.TextToSpeech
import android.speech.tts.UtteranceProgressListener
import android.util.Log
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.withTimeoutOrNull

/**
 * Reads reminders aloud with the phone's own text-to-speech engine: offline, free, no server.
 * Off by default; it stays quiet when the phone is on silent/vibrate or in Do Not Disturb.
 */
class Speaker(private val context: Context) {
    enum class Result { SPOKEN, DISABLED, MUTED, NO_VOICE }

    private val prefs = context.getSharedPreferences("voice", Context.MODE_PRIVATE)

    var enabled: Boolean
        get() = prefs.getBoolean(KEY_ENABLED, false)
        set(value) = prefs.edit().putBoolean(KEY_ENABLED, value).apply()

    /** Speaks [lines] in order and returns when done (or after [MAX_SPEECH_MS], so a broadcast never overruns). */
    suspend fun say(lines: List<String>, force: Boolean = false): Result {
        if (lines.isEmpty()) return Result.SPOKEN
        if (!enabled && !force) return Result.DISABLED
        if (!canMakeSound()) return Result.MUTED
        val ready = CompletableDeferred<Boolean>()
        val tts = TextToSpeech(context.applicationContext) { status -> ready.complete(status == TextToSpeech.SUCCESS) }
        try {
            if (withTimeoutOrNull(INIT_TIMEOUT_MS) { ready.await() } != true) return Result.NO_VOICE
            // Speak in the app's language (Spanish for now), not whatever the engine defaults to.
            val locale = context.resources.configuration.locales[0]
            val lang = tts.setLanguage(locale)
            if (lang == TextToSpeech.LANG_MISSING_DATA || lang == TextToSpeech.LANG_NOT_SUPPORTED) return Result.NO_VOICE
            tts.setAudioAttributes(
                AudioAttributes.Builder()
                    .setUsage(AudioAttributes.USAGE_NOTIFICATION)
                    .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
                    .build(),
            )
            val done = CompletableDeferred<Unit>()
            val last = "line-${lines.lastIndex}"
            tts.setOnUtteranceProgressListener(object : UtteranceProgressListener() {
                override fun onStart(utteranceId: String?) = Unit
                override fun onDone(utteranceId: String?) { if (utteranceId == last) done.complete(Unit) }
                @Deprecated("Deprecated in Java")
                override fun onError(utteranceId: String?) { done.complete(Unit) }
            })
            lines.forEachIndexed { i, line -> tts.speak(line, TextToSpeech.QUEUE_ADD, null, "line-$i") }
            withTimeoutOrNull(MAX_SPEECH_MS) { done.await() }
            return Result.SPOKEN
        } catch (e: Exception) {
            Log.w(TAG, "speech failed", e)
            return Result.NO_VOICE
        } finally {
            tts.shutdown()
        }
    }

    /** Opens the system screen that downloads voices for the TTS engine. */
    fun installVoiceIntent(): Intent =
        Intent(TextToSpeech.Engine.ACTION_INSTALL_TTS_DATA).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)

    private fun canMakeSound(): Boolean {
        val audio = context.getSystemService(AudioManager::class.java)
        val nm = context.getSystemService(NotificationManager::class.java)
        return audio.ringerMode == AudioManager.RINGER_MODE_NORMAL &&
            nm.currentInterruptionFilter == NotificationManager.INTERRUPTION_FILTER_ALL
    }

    private companion object {
        const val TAG = "Speaker"
        const val KEY_ENABLED = "enabled"
        const val INIT_TIMEOUT_MS = 3_000L
        const val MAX_SPEECH_MS = 6_000L
    }
}
