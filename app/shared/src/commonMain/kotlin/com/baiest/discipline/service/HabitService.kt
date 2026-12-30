package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.HydrationEntity
import com.baiest.discipline.data.PomodoroEntity
import com.baiest.discipline.data.tx
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Rules
import com.baiest.discipline.domain.ValidationError
import com.baiest.discipline.domain.validate
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.datetime.Instant
import kotlin.time.Duration.Companion.minutes

data class DrinkResult(val count: Int, val goal: Int, val goalReached: Boolean)

class HabitService(
    private val db: AppDatabase,
    private val log: ActivityLog,
    private val settings: SettingsService,
    private val clock: AppClock,
) {
    private val dao get() = db.habits()

    // ── Hydration ────────────────────────────────────────────────────────────

    /** Emits today's view: the count shows 0 when the stored day is stale (lazy daily reset). */
    fun observeHydration(): Flow<HydrationEntity> = dao.observeHydration().map { h ->
        val today = Rules.localDate(clock.now(), clock.zone()).toString()
        val row = h ?: HydrationEntity()
        if (row.lastResetDate != today) row.copy(currentCount = 0) else row
    }

    suspend fun setWaterGoal(goal: Int) {
        validate(goal in 1..50, ValidationError.WATER_GOAL_OUT_OF_RANGE)
        val now = clock.now()
        db.tx {
            val h = dao.hydration() ?: HydrationEntity()
            val s = settings.get()
            val next = Rules.pushOutOfSleep(
                now + Rules.hydrationIntervalMinutes(goal).minutes, clock.zone(), s.sleepStartHour, s.sleepEndHour
            )
            dao.upsertHydration(h.copy(dailyGoal = goal, nextRemindAt = next.toEpochMilliseconds()))
        }
    }

    suspend fun disableWater() {
        db.tx { dao.hydration()?.let { dao.upsertHydration(it.copy(dailyGoal = 0, nextRemindAt = null)) } }
    }

    /** Logs a glass, and once per day that the goal was reached. */
    suspend fun drink(): DrinkResult {
        val now = clock.now()
        val tz = clock.zone()
        val today = Rules.localDate(now, tz).toString()
        return db.tx {
            val h = dao.hydration() ?: HydrationEntity()
            val s = settings.get()
            val count = (if (h.lastResetDate == today) h.currentCount else 0) + 1
            log.record(ProgressKind.WATER, "", now)
            val reached = h.dailyGoal > 0 && count >= h.dailyGoal && h.bonusPaidDate != today
            if (reached) log.record(ProgressKind.WATER_BONUS, "", now)
            val next = if (h.dailyGoal > 0) Rules.pushOutOfSleep(
                now + Rules.hydrationIntervalMinutes(h.dailyGoal).minutes, tz, s.sleepStartHour, s.sleepEndHour
            ).toEpochMilliseconds() else null
            dao.upsertHydration(
                h.copy(
                    currentCount = count, lastResetDate = today, nextRemindAt = next,
                    bonusPaidDate = if (reached) today else h.bonusPaidDate,
                )
            )
            DrinkResult(count, h.dailyGoal, reached)
        }
    }

    /** Takes back the last glass logged today (and the goal mark if it no longer holds). */
    suspend fun undoDrink(): Int {
        val now = clock.now()
        val tz = clock.zone()
        val today = Rules.localDate(now, tz).toString()
        val todayStart = Rules.startOfDay(now, tz)
        return db.tx {
            val h = dao.hydration() ?: return@tx 0
            val count = if (h.lastResetDate == today) h.currentCount else 0
            if (count == 0) return@tx 0
            log.revokeLatest(ProgressKind.WATER, todayStart)
            val newCount = count - 1
            val dropBonus = h.bonusPaidDate == today && newCount < h.dailyGoal
            if (dropBonus) log.revokeLatest(ProgressKind.WATER_BONUS, todayStart)
            dao.upsertHydration(h.copy(currentCount = newCount, bonusPaidDate = if (dropBonus) "" else h.bonusPaidDate))
            newCount
        }
    }

    suspend fun snoozeWater() {
        val now = clock.now()
        db.tx {
            dao.hydration()?.let { dao.upsertHydration(it.copy(nextRemindAt = (now + Limits.WATER_SNOOZE_MINUTES.minutes).toEpochMilliseconds())) }
        }
    }

    // ── Exercise / reading sessions ─────────────────────────────────────────

    fun observeSessions(): Flow<List<HabitSessionEntity>> = dao.observeSessions()

    /** Adds a session, or updates and re-enables an existing one with the same name. */
    suspend fun upsertSession(type: HabitType, name: String, time: String, durationMinutes: Int) {
        val clean = name.trim().ifEmpty { "default" }
        validate(Rules.parseHHMM(time) != null, ValidationError.INVALID_TIME)
        val duration = when (type) {
            HabitType.READING -> durationMinutes.takeIf { it > 0 } ?: Limits.READING_DURATION_MINUTES
            HabitType.EXERCISE -> durationMinutes
        }
        validate(duration in 1..480, ValidationError.DURATION_OUT_OF_RANGE)
        db.tx {
            val existing = dao.sessionByName(type.name, clean)
            if (existing != null) {
                dao.updateSession(existing.copy(time = time, durationMinutes = duration, enabled = true))
            } else {
                dao.insertSession(HabitSessionEntity(type = type.name, name = clean, time = time, durationMinutes = duration, createdAt = clock.now().toEpochMilliseconds()))
            }
        }
    }

    suspend fun setSessionEnabled(id: Long, enabled: Boolean) {
        db.tx { dao.session(id)?.let { dao.updateSession(it.copy(enabled = enabled)) } }
    }

    suspend fun deleteSession(id: Long) {
        db.tx { dao.deleteSession(id) }
    }

    suspend fun startSession(id: Long) {
        val now = clock.now().toEpochMilliseconds()
        db.tx { dao.session(id)?.let { dao.updateSession(it.copy(startedAt = now, pausedAt = null, nextRemindAt = null, lastRemindedAt = it.lastRemindedAt ?: now)) } }
    }

    /** Stops the clock of a running session; it neither advances nor completes until [resumeSession]. */
    suspend fun pauseSession(id: Long) {
        val now = clock.now().toEpochMilliseconds()
        db.tx {
            val s = dao.session(id) ?: return@tx
            if (s.startedAt != null && s.pausedAt == null) dao.updateSession(s.copy(pausedAt = now))
        }
    }

    suspend fun resumeSession(id: Long) {
        val now = clock.now().toEpochMilliseconds()
        db.tx {
            val s = dao.session(id) ?: return@tx
            if (s.pausedAt != null) dao.updateSession(s.copy(startedAt = now - s.elapsedMs(now), pausedAt = null))
        }
    }

    /** "Hoy no": cancels the follow-up nag and marks the slot as handled for today. It still counts as not done. */
    suspend fun skipSession(id: Long) {
        val now = clock.now().toEpochMilliseconds()
        db.tx { dao.session(id)?.let { dao.updateSession(it.copy(nextRemindAt = null, lastRemindedAt = now, startedAt = null, pausedAt = null)) } }
    }

    /** Completes a running session immediately (manual finish). */
    suspend fun finishSession(id: Long) {
        val now = clock.now()
        db.tx { dao.session(id)?.let { completeSessionInTx(it, now) } }
    }

    /**
     * Undo for a tap on a session card: puts the session back as it was before ([previous]) and,
     * when that tap completed it, removes it from the log.
     */
    suspend fun restoreSession(previous: HabitSessionEntity, wasCompleted: Boolean) {
        val now = clock.now()
        db.tx {
            if (wasCompleted) {
                log.revokeLatest(DayService.sessionKind(HabitType.valueOf(previous.type)), Rules.startOfDay(now, clock.zone()))
            }
            // A deleted session comes back with its original id.
            if (dao.session(previous.id) != null) dao.updateSession(previous) else dao.insertSession(previous)
        }
    }

    internal suspend fun completeSessionInTx(s: HabitSessionEntity, now: Instant) {
        dao.updateSession(s.copy(startedAt = null, pausedAt = null, lastCompletedAt = now.toEpochMilliseconds(), nextRemindAt = null))
        log.record(DayService.sessionKind(HabitType.valueOf(s.type)), s.name, now)
    }

    // ── Pomodoro ─────────────────────────────────────────────────────────────

    fun observePomodoro(): Flow<PomodoroEntity?> = dao.observePomodoro()

    /** Creates (or resets) a session; the first block waits for the user to press start. */
    suspend fun startPomodoro(minutes: Int) {
        validate(minutes >= Limits.POMODORO_FOCUS_MINUTES, ValidationError.POMODORO_TOO_SHORT)
        val now = clock.now().toEpochMilliseconds()
        db.tx {
            dao.clearPomodoro()
            dao.insertPomodoro(
                PomodoroEntity(totalBlocks = Rules.pomodoroBlocks(minutes), phase = PomodoroPhase.WAITING.name, phaseStartedAt = now, createdAt = now)
            )
        }
    }

    suspend fun startPomodoroBlock() {
        val now = clock.now().toEpochMilliseconds()
        db.tx {
            val p = dao.pomodoro() ?: return@tx
            if (p.phase == PomodoroPhase.WAITING.name) dao.updatePomodoro(p.copy(phase = PomodoroPhase.FOCUS.name, phaseStartedAt = now))
        }
    }

    /** Stops the clock of the current focus block or break until [resumePomodoro]. */
    suspend fun pausePomodoro() {
        val now = clock.now().toEpochMilliseconds()
        db.tx {
            val p = dao.pomodoro() ?: return@tx
            val counting = p.phase == PomodoroPhase.FOCUS.name || p.phase == PomodoroPhase.BREAK.name
            if (counting && p.pausedAt == null) dao.updatePomodoro(p.copy(pausedAt = now))
        }
    }

    suspend fun resumePomodoro() {
        val now = clock.now().toEpochMilliseconds()
        db.tx {
            val p = dao.pomodoro() ?: return@tx
            if (p.pausedAt != null) dao.updatePomodoro(p.copy(phaseStartedAt = now - p.elapsedMs(now), pausedAt = null))
        }
    }

    suspend fun abandonPomodoro() {
        db.tx { dao.clearPomodoro() }
    }
}
