package com.discipline.discipline

import android.util.Log
import org.json.JSONObject
import java.io.File
import java.io.FileOutputStream
import java.net.HttpURLConnection
import java.net.URL

/**
 * Minimal ElevenLabs text-to-speech client.
 *
 * Synthesizes [text] to an MP3 file, using [TtsCache] to avoid redundant API calls.
 * All network I/O is blocking — call from a background thread.
 */
internal class ElevenLabsClient(
    private val apiKey: String,
    private val voiceId: String,
    private val modelId: String = TtsConstants.ELEVENLABS_MODEL_ID,
    private val cache: TtsCache,
) : TtsSynthesizer {
    companion object {
        private const val TAG = "ElevenLabsClient"
    }

    /**
     * Returns a local MP3 [File] for [text], synthesizing via ElevenLabs if not cached.
     * @throws IllegalStateException if [apiKey] is empty or the API returns an error.
     */
    override fun synthesize(text: String): File {
        cache.get(voiceId, modelId, text)?.let {
            Log.d(TAG, "Cache hit: ${it.name}")
            return it
        }

        check(apiKey.isNotEmpty()) {
            "ELEVENLABS_API_KEY is not set — rebuild with elevenlabs.api.key in local.properties"
        }

        Log.d(TAG, "Synthesizing: ${text.take(60)}…")

        val url  = URL("${TtsConstants.ELEVENLABS_BASE_URL}/text-to-speech/$voiceId")
        val body = JSONObject().apply {
            put("text", text)
            put("model_id", modelId)
        }.toString().toByteArray(Charsets.UTF_8)

        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "POST"
            setRequestProperty("xi-api-key", apiKey)
            setRequestProperty("Content-Type", "application/json")
            setRequestProperty("Accept", "audio/mpeg")
            doOutput            = true
            connectTimeout      = TtsConstants.HTTP_CONNECT_TIMEOUT
            readTimeout         = TtsConstants.HTTP_READ_TIMEOUT
            outputStream.use { it.write(body) }
        }

        try {
            val code = conn.responseCode
            check(code == 200) {
                val err = conn.errorStream?.bufferedReader()?.readText() ?: "no body"
                "ElevenLabs HTTP $code: $err"
            }

            val dest = cache.fileFor(voiceId, modelId, text)
            FileOutputStream(dest).use { out -> conn.inputStream.use { it.copyTo(out) } }
            Log.d(TAG, "Saved ${dest.length()} bytes → ${dest.name}")
            return dest
        } finally {
            conn.disconnect()
        }
    }
}
