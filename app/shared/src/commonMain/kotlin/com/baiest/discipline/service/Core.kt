package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.MetaEntity
import com.baiest.discipline.data.ProgressEntity
import com.baiest.discipline.data.StatsEntity
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Settings
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.datetime.Clock
import kotlinx.datetime.Instant
import kotlinx.datetime.TimeZone

/** Injectable time source so rules are testable. */
interface AppClock {
    fun now(): Instant
    fun zone(): TimeZone
}

object SystemAppClock : AppClock {
    override fun now(): Instant = Clock.System.now()
    override fun zone(): TimeZone = TimeZone.currentSystemDefault()
}

/** Settings + daily-job markers stored in the meta table. */
class SettingsService(private val db: AppDatabase) {
    private val meta get() = db.meta()

    val settings: Flow<Settings> = meta.observeAll().map { rows -> fromMap(rows.associate { it.key to it.value }) }

    suspend fun get(): Settings = fromMap(meta.all().associate { it.key to it.value })

    suspend fun update(transform: (Settings) -> Settings) {
        val s = transform(get())
        mapOf(
            K_NAME to s.name,
            K_SLEEP_START to s.sleepStartHour.toString(),
            K_SLEEP_END to s.sleepEndHour.toString(),
            K_REMINDER_H to s.reminderHour.toString(),
            K_REMINDER_M to s.reminderMinute.toString(),
            K_NAG_AFTER to s.nagAfterMinutes.toString(),
            K_MAX_NAGS to s.maxNags.toString(),
            K_REC_NAG to s.recurringNagIntervalMinutes.toString(),
            K_UNDO to s.undoMinutes.toString(),
        ).forEach { (k, v) -> meta.put(MetaEntity(k, v)) }
    }

    suspend fun marker(key: String): String? = meta.get(key)
    suspend fun setMarker(key: String, value: String) = meta.put(MetaEntity(key, value))

    private fun fromMap(m: Map<String, String>): Settings {
        val d = Settings()
        fun int(k: String, def: Int) = m[k]?.toIntOrNull() ?: def
        return Settings(
            name = m[K_NAME] ?: d.name,
            sleepStartHour = int(K_SLEEP_START, d.sleepStartHour),
            sleepEndHour = int(K_SLEEP_END, d.sleepEndHour),
            reminderHour = int(K_REMINDER_H, d.reminderHour),
            reminderMinute = int(K_REMINDER_M, d.reminderMinute),
            nagAfterMinutes = int(K_NAG_AFTER, d.nagAfterMinutes),
            maxNags = int(K_MAX_NAGS, d.maxNags),
            recurringNagIntervalMinutes = int(K_REC_NAG, d.recurringNagIntervalMinutes),
            undoMinutes = int(K_UNDO, d.undoMinutes),
        )
    }

    companion object {
        private const val K_NAME = "settings.name"
        private const val K_SLEEP_START = "settings.sleepStart"
        private const val K_SLEEP_END = "settings.sleepEnd"
        private const val K_REMINDER_H = "settings.reminderHour"
        private const val K_REMINDER_M = "settings.reminderMinute"
        private const val K_NAG_AFTER = "settings.nagAfter"
        private const val K_MAX_NAGS = "settings.maxNags"
        private const val K_REC_NAG = "settings.recurringNag"
        private const val K_UNDO = "settings.undo"
    }
}

/**
 * Points ledger. Every change writes an immutable progress row; balance never drops below 0;
 * lifetime XP (used for levels) only grows. Must be called inside a transaction.
 */
class Ledger(private val db: AppDatabase) {
    suspend fun award(kind: ProgressKind, points: Int, subject: String, at: Instant, taskId: Long? = null) {
        if (points == 0) return
        db.progress().insert(
            ProgressEntity(taskId = taskId, kind = kind.name, subject = subject, points = points, createdAt = at.toEpochMilliseconds())
        )
        val s = db.stats().get() ?: StatsEntity()
        db.stats().upsert(
            s.copy(
                points = (s.points + points).coerceAtLeast(0),
                // Level XP only grows from rewards; reversals of a reward (undo, chest revoked) take it back.
                // Penalties lower the spendable balance but never the level.
                lifetimeXp = when {
                    points > 0 -> s.lifetimeXp + points
                    kind == ProgressKind.UNDO || kind == ProgressKind.CHEST -> (s.lifetimeXp + points).coerceAtLeast(0)
                    else -> s.lifetimeXp
                },
            )
        )
    }

    /**
     * Takes back the latest reward of [kind] given since [from], as if it never happened:
     * the row is deleted (so counts and achievements forget it) and its XP is removed.
     * Returns the points taken back, 0 when there was nothing to undo.
     */
    suspend fun revokeLatest(kind: ProgressKind, from: Instant): Int {
        val row = db.progress().latestOfKind(kind.name, from.toEpochMilliseconds()) ?: return 0
        db.progress().delete(row.id)
        val s = db.stats().get() ?: StatsEntity()
        db.stats().upsert(
            s.copy(
                points = (s.points - row.points).coerceAtLeast(0),
                lifetimeXp = (s.lifetimeXp - row.points.coerceAtLeast(0)).coerceAtLeast(0),
            )
        )
        return row.points
    }

    fun observeStats(): Flow<StatsEntity> = db.stats().observe().map { it ?: StatsEntity() }
}
