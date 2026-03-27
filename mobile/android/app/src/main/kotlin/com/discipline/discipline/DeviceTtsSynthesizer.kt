package com.discipline.discipline

import android.content.Context
import android.os.Bundle
import android.speech.tts.TextToSpeech
import android.speech.tts.UtteranceProgressListener
import android.util.Log
import java.io.File
import java.util.Locale
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/**
 * [TtsSynthesizer] backed by the device's built-in [TextToSpeech] engine.
 *
 * Used as a fallback when the primary synthesizer (e.g. ElevenLabs) fails.
 * Audio is saved to a WAV file via [TextToSpeech.synthesizeToFile] so it goes
 * through the same [android.media.MediaPlayer] playback path as every other synthesizer.
 *
 * [synthesize] blocks the calling thread until synthesis completes or times out —
 * always call it from a background thread.
 *
 * Call [release] when the owning component is destroyed.
 */
internal class DeviceTtsSynthesizer(
    context: Context,
    private val cache: TtsCache,
) : TtsSynthesizer {

    companion object {
        private const val TAG             = "DeviceTtsSynthesizer"
        private const val SYNTHESIS_TIMEOUT_S = 30L
        private const val FILE_EXTENSION  = "wav"
        private const val VOICE_KEY       = "device"
    }

    private var tts: TextToSpeech? = null
    private var isReady = false

    init {
        tts = TextToSpeech(context.applicationContext) { status ->
            if (status == TextToSpeech.SUCCESS) {
                tts?.language = Locale.getDefault()
                isReady = true
                Log.d(TAG, "Engine ready (locale=${Locale.getDefault()})")
            } else {
                Log.e(TAG, "Engine init failed — status=$status")
            }
        }
    }

    override fun synthesize(text: String): File {
        val engine = tts
        check(isReady && engine != null) { "Device TTS engine not ready" }

        val locale = Locale.getDefault().toLanguageTag()

        cache.get(VOICE_KEY, locale, text, FILE_EXTENSION)?.let {
            Log.d(TAG, "Cache hit: ${it.name}")
            return it
        }

        val dest      = cache.fileFor(VOICE_KEY, locale, text, FILE_EXTENSION)
        val latch     = CountDownLatch(1)
        val utteranceId = "device_${System.currentTimeMillis()}"
        var errorMsg: String? = null

        engine.setOnUtteranceProgressListener(object : UtteranceProgressListener() {
            override fun onStart(id: String?) {}
            override fun onDone(id: String?) {
                if (id == utteranceId) latch.countDown()
            }
            @Deprecated("Deprecated in Java")
            override fun onError(id: String?) {
                if (id == utteranceId) {
                    errorMsg = "utterance error"
                    latch.countDown()
                }
            }
        })

        engine.synthesizeToFile(text, Bundle(), dest, utteranceId)

        val completed = latch.await(SYNTHESIS_TIMEOUT_S, TimeUnit.SECONDS)
        check(completed) { "Device TTS timed out after ${SYNTHESIS_TIMEOUT_S}s" }
        check(errorMsg == null) { "Device TTS synthesis failed: $errorMsg" }
        check(dest.exists() && dest.length() > 0) { "Device TTS produced an empty file" }

        Log.d(TAG, "Synthesized ${dest.length()} bytes → ${dest.name}")
        return dest
    }

    /** Releases the TTS engine. Call from [android.app.Service.onDestroy]. */
    fun release() {
        tts?.stop()
        tts?.shutdown()
        tts = null
        isReady = false
    }
}
