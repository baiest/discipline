package com.discipline.discipline

internal object TtsConstants {
    // ElevenLabs
    const val ELEVENLABS_BASE_URL = "https://api.elevenlabs.io/v1"
    const val ELEVENLABS_MODEL_ID  = "eleven_multilingual_v2"

    // Foreground service notification
    const val FG_CHANNEL_ID      = "discipline_reader_fg"
    const val FG_NOTIFICATION_ID = 1001

    // WakeLock
    const val WAKELOCK_TAG     = "discipline:tts_wakelock"
    const val WAKELOCK_TIMEOUT = 60_000L

    // Cache
    const val CACHE_DIR = "tts_cache"

    // Timings
    const val QUEUE_DELAY_MS        = 500L
    const val HTTP_CONNECT_TIMEOUT  = 15_000
    const val HTTP_READ_TIMEOUT     = 30_000

    // Notification interception
    val WATCHED_PACKAGES = setOf(
        "org.telegram.messenger",
        "org.thunderdog.challegram",
        "com.discipline.discipline",
    )

    /** Zero-width space prepended to bot messages so we only read those. */
    const val BOT_MARKER = "\u200B"
}
