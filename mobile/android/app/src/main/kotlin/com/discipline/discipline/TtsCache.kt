package com.discipline.discipline

import android.content.Context
import android.util.Log
import java.io.File
import java.security.MessageDigest

/**
 * Disk cache for synthesized TTS audio files.
 * Files are keyed by SHA-256(voiceId:modelId:text) and live in [Context.getCacheDir]/tts_cache.
 * No expiry — entries are valid indefinitely.
 */
internal class TtsCache(context: Context) {

    private val cacheDir = File(context.cacheDir, TtsConstants.CACHE_DIR).also { it.mkdirs() }

    /** Returns the cached file if it exists and is non-empty, null otherwise. */
    fun get(voiceId: String, modelId: String, text: String, extension: String = "mp3"): File? {
        val file = fileFor(voiceId, modelId, text, extension)
        return if (file.exists() && file.length() > 0) file else null
    }

    /** Returns the file where [text] should be stored (may not exist yet). */
    fun fileFor(voiceId: String, modelId: String, text: String, extension: String = "mp3"): File {
        val key = sha256("$voiceId:$modelId:$text")
        return File(cacheDir, "$key.$extension")
    }

    private fun sha256(input: String): String {
        val digest = MessageDigest.getInstance("SHA-256").digest(input.toByteArray(Charsets.UTF_8))
        return digest.joinToString("") { "%02x".format(it) }
    }
}
