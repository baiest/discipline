package com.discipline.discipline

import android.content.Context
import android.media.AudioAttributes
import android.media.AudioFocusRequest
import android.media.AudioManager
import android.media.MediaPlayer
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.PowerManager
import android.util.Log
import java.io.File
import java.security.MessageDigest
import java.util.LinkedList
import java.util.Queue
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

/**
 * Manages the TTS playback pipeline:
 *  - Queues text messages for sequential playback.
 *  - Synthesizes audio on a background thread via [primary] synthesizer.
 *  - Falls back to [fallback] synthesizer if [primary] throws.
 *  - Plays each file through [MediaPlayer] using ALARM stream (bypasses silent mode).
 *  - Holds a [PowerManager.WakeLock] and audio focus during playback.
 *
 * Both [primary] and [fallback] are [TtsSynthesizer] — swap either without touching this class.
 * Call [release] when the owning component is destroyed.
 */
internal class TtsPlayer(
    context: Context,
    private val primary: TtsSynthesizer,
    private val fallback: TtsSynthesizer,
    private val fallbackRelease: (() -> Unit)? = null,
) {
    companion object {
        private const val TAG = "TtsPlayer"
    }

    private val appContext  = context.applicationContext
    private val mainHandler = Handler(Looper.getMainLooper())
    private val executor: ExecutorService = Executors.newSingleThreadExecutor()

    private val queue: Queue<String> = LinkedList()
    private val queued: MutableSet<String> = mutableSetOf() // SHA-256 hashes of queued texts
    private var isSpeaking              = false
    @Volatile private var isStopped     = false
    private var mediaPlayer: MediaPlayer? = null

    // Audio focus
    private val audioManager = appContext.getSystemService(Context.AUDIO_SERVICE) as AudioManager
    private val ttsAudioAttributes = AudioAttributes.Builder()
        .setUsage(AudioAttributes.USAGE_ALARM)
        .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
        .setLegacyStreamType(AudioManager.STREAM_ALARM)
        .build()
    private val focusRequest: AudioFocusRequest? =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O)
            AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT_MAY_DUCK)
                .setAudioAttributes(ttsAudioAttributes)
                .setAcceptsDelayedFocusGain(false)
                .setOnAudioFocusChangeListener {}
                .build()
        else null

    // WakeLock
    private val wakeLock: PowerManager.WakeLock =
        (appContext.getSystemService(Context.POWER_SERVICE) as PowerManager)
            .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, TtsConstants.WAKELOCK_TAG)

    // ── Public API ────────────────────────────────────────────────────────────

    /** Enqueues [text] for spoken playback. Silently drops duplicates already in the queue. Safe to call from any thread. */
    fun enqueue(text: String) {
        isStopped = false
        mainHandler.post {
            val hash = sha256(text)
            if (!queued.add(hash)) {
                Log.d(TAG, "Duplicate message dropped: ${text.take(40)}")
                return@post
            }
            queue.offer(text)
            if (!isSpeaking) speakNext()
        }
    }

    /** Stops current playback and discards the queue. Safe to call from any thread. */
    fun stop() {
        isStopped = true
        mainHandler.post {
            queue.clear()
            queued.clear()
            isSpeaking = false
            mediaPlayer?.stop()
            mediaPlayer?.release()
            mediaPlayer = null
            abandonAudioFocus()
            releaseWakeLock()
            Log.d(TAG, "Stopped and queue cleared")
        }
    }

    /** Releases all resources. Call from [android.app.Service.onDestroy]. */
    fun release() {
        stop()
        fallbackRelease?.invoke()
        executor.shutdownNow()
    }

    // ── Internal playback loop ────────────────────────────────────────────────

    private fun speakNext() {
        if (queue.isEmpty() || isSpeaking) return
        val text = queue.poll() ?: return
        val hash = sha256(text)
        // Keep hash in queued until playback completes to block duplicates during synthesis.

        isSpeaking = true
        acquireWakeLock()
        requestAudioFocus()

        executor.execute {
            val file = trySynthesize(text)
            if (file != null) {
                mainHandler.post { playFile(file, hash) }
            } else {
                queued.remove(hash)
                isSpeaking = false
                mainHandler.postDelayed({ speakNext() }, TtsConstants.QUEUE_DELAY_MS)
            }
        }
    }

    private fun trySynthesize(text: String): File? {
        try {
            return primary.synthesize(text)
        } catch (e: Exception) {
            Log.e(TAG, "Primary TTS failed, trying fallback: ${e.message}")
        }
        try {
            return fallback.synthesize(text)
        } catch (e: Exception) {
            Log.e(TAG, "Fallback TTS also failed: ${e.message}")
        }
        return null
    }

    private fun playFile(file: File, hash: String) {
        if (isStopped) {
            Log.d(TAG, "Playback skipped — stopped while synthesizing")
            queued.remove(hash)
            isSpeaking = false
            return
        }
        try {
            mediaPlayer?.release()
            mediaPlayer = MediaPlayer().apply {
                setAudioAttributes(ttsAudioAttributes)
                setDataSource(file.absolutePath)
                prepare()
                setOnCompletionListener {
                    it.release()
                    mediaPlayer = null
                    queued.remove(hash)
                    isSpeaking  = false
                    if (queue.isEmpty()) {
                        abandonAudioFocus()
                        releaseWakeLock()
                    }
                    mainHandler.postDelayed({ speakNext() }, TtsConstants.QUEUE_DELAY_MS)
                }
                setOnErrorListener { _, what, extra ->
                    Log.e(TAG, "MediaPlayer error: what=$what extra=$extra")
                    release()
                    mediaPlayer = null
                    queued.remove(hash)
                    isSpeaking  = false
                    mainHandler.postDelayed({ speakNext() }, TtsConstants.QUEUE_DELAY_MS)
                    true
                }
                start()
            }
            Log.d(TAG, "Playing: ${file.name}")
        } catch (e: Exception) {
            Log.e(TAG, "playFile error: ${e.message}")
            queued.remove(hash)
            isSpeaking = false
            mainHandler.postDelayed({ speakNext() }, TtsConstants.QUEUE_DELAY_MS)
        }
    }

    // ── Audio focus ───────────────────────────────────────────────────────────

    private fun requestAudioFocus() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            focusRequest?.let { audioManager.requestAudioFocus(it) }
        } else {
            @Suppress("DEPRECATION")
            audioManager.requestAudioFocus(null, AudioManager.STREAM_ALARM, AudioManager.AUDIOFOCUS_GAIN_TRANSIENT_MAY_DUCK)
        }
    }

    private fun abandonAudioFocus() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            focusRequest?.let { audioManager.abandonAudioFocusRequest(it) }
        } else {
            @Suppress("DEPRECATION")
            audioManager.abandonAudioFocus(null)
        }
    }

    // ── WakeLock ──────────────────────────────────────────────────────────────

    private fun sha256(input: String): String {
        val digest = MessageDigest.getInstance("SHA-256").digest(input.toByteArray(Charsets.UTF_8))
        return digest.joinToString("") { "%02x".format(it) }
    }

    private fun acquireWakeLock() {
        if (!wakeLock.isHeld) wakeLock.acquire(TtsConstants.WAKELOCK_TIMEOUT)
    }

    private fun releaseWakeLock() {
        if (wakeLock.isHeld) wakeLock.release()
    }
}
