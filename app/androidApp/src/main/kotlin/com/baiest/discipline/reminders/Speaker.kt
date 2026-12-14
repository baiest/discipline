package com.baiest.discipline.reminders

import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.media.AudioAttributes
import android.media.AudioFocusRequest
import android.media.AudioManager
import android.media.MediaPlayer
import android.os.Build
import android.os.Bundle
import android.speech.tts.TextToSpeech
import android.speech.tts.UtteranceProgressListener
import android.util.Log
import com.baiest.discipline.R
import java.io.File
import java.util.Locale
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.withTimeoutOrNull

/**
 * Reads reminders aloud with the phone's own text-to-speech engine: offline, free, no server.
 * Off by default; it stays quiet when the phone is on silent/vibrate or in Do Not Disturb.
 *
 * The engine only *writes* the speech to a file; this app plays it. Android mutes background audio,
 * and the engine is a background app, so letting it play directly is silent when the phone is asleep.
 * Played from [SpeechService] (foreground), the file is heard.
 */
class Speaker(private val context: Context) {
    enum class Result { SPOKEN, DISABLED, MUTED, NO_VOICE }

    private val prefs = context.getSharedPreferences("voice", Context.MODE_PRIVATE)

    var enabled: Boolean
        get() = prefs.getBoolean(KEY_ENABLED, false)
        set(value) = prefs.edit().putBoolean(KEY_ENABLED, value).apply()

    /** Speaks [lines] in order and returns when done (or after [MAX_SPEECH_MS]). */
    suspend fun say(lines: List<String>, force: Boolean = false): Result {
        if (lines.isEmpty()) return Result.SPOKEN
        if (!enabled && !force) return Result.DISABLED
        if (!canMakeSound()) return Result.MUTED
        val ready = CompletableDeferred<Boolean>()
        val tts = TextToSpeech(context.applicationContext) { status -> ready.complete(status == TextToSpeech.SUCCESS) }
        try {
            if (withTimeoutOrNull(INIT_TIMEOUT_MS) { ready.await() } != true) return Result.NO_VOICE
            // Speak in the app's language (Spanish), not the phone's: the text is Spanish either way.
            if (!pickVoice(tts)) return Result.NO_VOICE
            val file = File(context.cacheDir, "speech.wav")
            val written = CompletableDeferred<Boolean>()
            tts.setOnUtteranceProgressListener(object : UtteranceProgressListener() {
                override fun onStart(utteranceId: String?) = Unit
                override fun onDone(utteranceId: String?) { written.complete(true) }
                @Deprecated("Deprecated in Java")
                override fun onError(utteranceId: String?) { written.complete(false) }
            })
            if (tts.synthesizeToFile(lines.joinToString(". "), Bundle(), file, UTTERANCE) != TextToSpeech.SUCCESS) return Result.NO_VOICE
            if (withTimeoutOrNull(SYNTH_TIMEOUT_MS) { written.await() } != true) return Result.NO_VOICE
            play(file)
            return Result.SPOKEN
        } catch (e: Exception) {
            Log.w(TAG, "speech failed", e)
            return Result.NO_VOICE
        } finally {
            tts.shutdown()
        }
    }

    private fun pickVoice(tts: TextToSpeech): Boolean {
        val wanted = Locale.forLanguageTag(context.getString(R.string.speech_locale))
        return listOf(wanted, Locale(wanted.language), context.resources.configuration.locales[0]).any { locale ->
            tts.setLanguage(locale).let { it != TextToSpeech.LANG_MISSING_DATA && it != TextToSpeech.LANG_NOT_SUPPORTED }
        }
    }

    /** Plays the synthesized file on the notification stream, ducking music meanwhile. */
    private suspend fun play(file: File) {
        val attrs = AudioAttributes.Builder()
            .setUsage(AudioAttributes.USAGE_NOTIFICATION)
            .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
            .build()
        val audio = context.getSystemService(AudioManager::class.java)
        val focus = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT_MAY_DUCK).setAudioAttributes(attrs).build()
                .also { audio.requestAudioFocus(it) }
        } else null
        val done = CompletableDeferred<Unit>()
        val player = MediaPlayer()
        try {
            player.setAudioAttributes(attrs)
            player.setDataSource(file.path)
            player.setOnCompletionListener { done.complete(Unit) }
            player.setOnErrorListener { _, _, _ -> done.complete(Unit); true }
            player.prepare()
            player.start()
            withTimeoutOrNull(MAX_SPEECH_MS) { done.await() }
        } finally {
            player.release()
            if (focus != null && Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) audio.abandonAudioFocusRequest(focus)
            file.delete()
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
        const val UTTERANCE = "speech"
        const val INIT_TIMEOUT_MS = 8_000L
        const val SYNTH_TIMEOUT_MS = 10_000L
        const val MAX_SPEECH_MS = 30_000L
    }
}
