package com.discipline.discipline

import java.io.File

/**
 * Contract for any TTS synthesis backend.
 *
 * Implementations must be safe to call from a background thread.
 * On success, return a local audio [File] ready for [android.media.MediaPlayer].
 * On failure, throw an exception — the caller decides whether to try a fallback.
 */
internal interface TtsSynthesizer {
    fun synthesize(text: String): File
}
