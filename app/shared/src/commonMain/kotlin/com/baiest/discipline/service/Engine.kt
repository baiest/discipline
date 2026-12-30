package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.StatsEntity
import com.baiest.discipline.data.tx
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.Message
import com.baiest.discipline.domain.Notice
import com.baiest.discipline.domain.NoticeKind
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.domain.Rules
import com.baiest.discipline.domain.Settings
import com.baiest.discipline.domain.TaskStatus
import kotlinx.datetime.DateTimeUnit
import kotlinx.datetime.DayOfWeek
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDate
import kotlinx.datetime.TimeZone
import kotlinx.datetime.minus
import kotlinx.datetime.plus
import kotlinx.datetime.toLocalDateTime
import kotlin.time.Duration.Companion.days
import kotlin.time.Duration.Companion.hours
import kotlin.time.Duration.Companion.minutes
import kotlin.time.Duration.Companion.seconds

/**
 * Local replacement for the Go scheduler jobs. The platform calls [tick] whenever an alarm
 * fires (and on app start / boot / data change), shows the returned notices, then schedules
 * one exact alarm at [nextWakeAt]. Every step is idempotent, so extra ticks are harmless.
 */
class Engine(
    private val db: AppDatabase,
    private val log: ActivityLog,
    private val settings: SettingsService,
    private val habits: HabitService,
    private val days: DayService,
    private val clock: AppClock,
) {
    suspend fun tick(now: Instant = clock.now()): List<Notice> {
        val s = settings.get()
        val tz = clock.zone()
        val out = mutableListOf<Notice>()
        db.tx {
            dailyJobs(now, tz, s, out)
            val asleep = Rules.inSleepWindow(now, tz, s.sleepStartHour, s.sleepEndHour)
            if (!asleep) {
                taskReminders(now, s, out)
                nags(now, s, out)
                hydration(now, tz, s, out)
            }
            sessions(now, tz, out)
            pomodoro(now, out)
        }
        return out
    }

    // ── Daily jobs (guarded by date markers so each runs once per day) ───────

    private suspend fun dailyJobs(now: Instant, tz: TimeZone, s: Settings, out: MutableList<Notice>) {
        val today = Rules.localDate(now, tz).toString()

        // Midnight reset. First launch only records the marker.
        val lastReset = settings.marker(M_RESET)
        if (settings.marker(M_HISTORY) == null) {
            if (lastReset != null) days.rebuildHistory(until = LocalDate.parse(lastReset))
            settings.setMarker(M_HISTORY, today)
        }
        if (lastReset == null) settings.setMarker(M_RESET, today)
        else if (lastReset != today) {
            dailyReset(LocalDate.parse(lastReset), now, tz)
            settings.setMarker(M_RESET, today)
        }

        suspend fun once(marker: String, hour: Int, minute: Int, window: kotlin.time.Duration, block: suspend () -> Unit) {
            val at = Rules.todayAt(now, tz, hour, minute)
            if (now >= at && now < at + window && settings.marker(marker) != today) {
                block()
                settings.setMarker(marker, today)
            }
        }

        val name = s.name
        once(M_GOOD_MORNING, s.sleepEndHour, 0, 3.hours) {
            out += Notice("good-morning", Message.GoodMorning(name, openTodayCount(now, tz)))
        }
        once(M_SUMMARY, s.reminderHour, s.reminderMinute, 3.hours) {
            out += Notice("summary", Message.DailySummary(openTodayCount(now, tz)))
        }
        // Recurring morning nag: restart the nag cycle of stalled recurring tasks.
        once(M_MORNING_NAG, s.reminderHour, s.reminderMinute, 12.hours) {
            if (!Rules.inSleepWindow(now, tz, s.sleepStartHour, s.sleepEndHour)) {
                db.tasks().stalledRecurring(now.toEpochMilliseconds()).forEach { t ->
                    db.tasks().update(t.copy(remindedAt = now.toEpochMilliseconds(), nagCount = 0, updatedAt = now.toEpochMilliseconds()))
                    out += Notice("task-${t.id}", Message.MorningNag(name, t.title), taskId = t.id)
                }
            }
        }
        once(M_GOOD_NIGHT, s.sleepStartHour, 0, 2.hours) {
            val score = days.score(Rules.localDate(now, tz))
            out += Notice("good-night", Message.GoodNight(name, openTodayCount(now, tz), score.percent))
        }
        if (now.toLocalDateTime(tz).dayOfWeek == DayOfWeek.SUNDAY) {
            once(M_WEEKLY, 9, 0, 6.hours) {
                val to = now.toEpochMilliseconds() + 1
                val from = (now - 7.days).toEpochMilliseconds()
                val weekAgo = Rules.localDate(now, tz).minus(7, DateTimeUnit.DAY).toString()
                val percent = StatsService.averagePercent(days.closed().filter { it.date in weekAgo..<today }.map { it.score() }) ?: 0
                val done = (db.progress().countKindBetween(ProgressKind.TASK.name, from, to) -
                    db.progress().countKindBetween(ProgressKind.UNDO.name, from, to)).coerceAtLeast(0)
                val streak = db.stats().get()?.streak ?: 0
                out += Notice("weekly", Message.WeeklyReport(percent, streak, done, openTodayCount(now, tz)))
            }
        }
    }

    private suspend fun openTodayCount(now: Instant, tz: TimeZone): Int =
        db.tasks().openForDay(Rules.endOfDay(now, tz).toEpochMilliseconds()).size

    /**
     * Midnight reset: freezes the score of every day since [lastReset] (several when the phone was
     * off), updates the streak, then brings overdue and failed recurring tasks back to pending.
     */
    internal suspend fun dailyReset(lastReset: LocalDate, now: Instant, tz: TimeZone) {
        val today = Rules.localDate(now, tz)
        val nowMs = now.toEpochMilliseconds()

        var stats = db.stats().get() ?: StatsEntity()
        var day = lastReset
        while (day < today) {
            val streak = Rules.streakAfter(stats.streak, days.close(day))
            stats = stats.copy(streak = streak, bestStreak = maxOf(stats.bestStreak, streak))
            day = day.plus(1, DateTimeUnit.DAY)
        }
        db.stats().upsert(stats)

        // Past-due tasks start the new day with a fresh reminder cycle.
        for (t in db.tasks().pendingPastDue(Rules.startOfDay(now, tz).toEpochMilliseconds())) {
            db.tasks().update(t.copy(status = TaskStatus.OVERDUE.name, updatedAt = nowMs))
        }
        for (t in db.tasks().revivable()) {
            val rec = Recurrence.valueOf(t.recurrence)
            val due = if (rec.isRecurring) Rules.nextOccurrence(t.dueAt?.let { Instant.fromEpochMilliseconds(it) }, rec, now, tz).toEpochMilliseconds()
            else t.dueAt
            db.tasks().update(t.copy(status = TaskStatus.PENDING.name, dueAt = due, remindedAt = null, nagCount = 0, updatedAt = nowMs))
        }
    }

    // ── Tasks ────────────────────────────────────────────────────────────────

    private suspend fun taskReminders(now: Instant, s: Settings, out: MutableList<Notice>) {
        for (t in db.tasks().dueForReminder(now.toEpochMilliseconds())) {
            db.tasks().update(t.copy(remindedAt = now.toEpochMilliseconds(), updatedAt = now.toEpochMilliseconds()))
            out += Notice("task-${t.id}", Message.TaskDue(t.title), taskId = t.id)
        }
    }

    private suspend fun nags(now: Instant, s: Settings, out: MutableList<Notice>) {
        for (t in db.tasks().nagCandidates(s.maxNags)) {
            val rec = Recurrence.valueOf(t.recurrence)
            val reminded = t.remindedAt ?: continue
            if (now.toEpochMilliseconds() - reminded < Rules.nagIntervalMinutes(rec, s).minutes.inWholeMilliseconds) continue
            val nowMs = now.toEpochMilliseconds()
            if (Rules.nagMakesOverdue(rec, t.nagCount, s.maxNags)) {
                db.tasks().update(t.copy(status = TaskStatus.OVERDUE.name, nagCount = t.nagCount + 1, remindedAt = nowMs, updatedAt = nowMs))
                out += Notice("task-${t.id}", Message.TaskOverdue(s.name, t.title), taskId = t.id)
            } else {
                db.tasks().update(t.copy(nagCount = t.nagCount + 1, remindedAt = nowMs, updatedAt = nowMs))
                val level = Rules.nagLevel(t.nagCount, s.maxNags)
                out += Notice("task-${t.id}", Message.TaskNag(level, s.name, t.title), taskId = t.id)
            }
        }
    }

    // ── Habits ───────────────────────────────────────────────────────────────

    private suspend fun hydration(now: Instant, tz: TimeZone, s: Settings, out: MutableList<Notice>) {
        val h = db.habits().hydration() ?: return
        val next = h.nextRemindAt ?: return
        if (h.dailyGoal <= 0 || now.toEpochMilliseconds() < next) return
        val today = Rules.localDate(now, tz).toString()
        val count = if (h.lastResetDate == today) h.currentCount else 0
        val nextAt = Rules.pushOutOfSleep(now + Rules.hydrationIntervalMinutes(h.dailyGoal).minutes, tz, s.sleepStartHour, s.sleepEndHour)
        db.habits().upsertHydration(h.copy(nextRemindAt = nextAt.toEpochMilliseconds()))
        if (count < h.dailyGoal) out += Notice("water", Message.Hydration(count + 1, h.dailyGoal))
    }

    private suspend fun sessions(now: Instant, tz: TimeZone, out: MutableList<Notice>) {
        val todayStart = Rules.startOfDay(now, tz).toEpochMilliseconds()
        val nowMs = now.toEpochMilliseconds()
        for (stored in db.habits().sessions()) {
            var sess = stored
            val type = HabitType.valueOf(sess.type)
            val pausedAt = sess.pausedAt
            if (pausedAt != null) {
                // A session left paused on an earlier day is dropped at its next time, or it would never remind again.
                val time = Rules.parseHHMM(sess.time)
                if (pausedAt >= todayStart || time == null || now < Rules.todayAt(now, tz, time.hour, time.minute)) continue
                sess = sess.copy(startedAt = null, pausedAt = null)
                db.habits().updateSession(sess)
            }
            // Auto-complete running sessions whose duration elapsed.
            if (sess.startedAt != null) {
                if (sess.elapsedMs(nowMs) >= sess.durationMinutes.minutes.inWholeMilliseconds) {
                    habits.completeSessionInTx(sess, now)
                    out += Notice("session-${sess.id}", Message.HabitDone(type, sess.durationMinutes), sessionId = sess.id)
                }
                continue
            }
            if (!sess.enabled) continue
            if ((sess.lastCompletedAt ?: 0) >= todayStart) continue
            val time = Rules.parseHHMM(sess.time) ?: continue
            val scheduled = Rules.todayAt(now, tz, time.hour, time.minute).toEpochMilliseconds()
            val remindedToday = (sess.lastRemindedAt ?: 0) >= todayStart
            if (!remindedToday && nowMs >= scheduled && nowMs - scheduled > Limits.SESSION_LATE_GRACE_MINUTES.minutes.inWholeMilliseconds) {
                // Too late to be useful (e.g. created at 18:47 for 07:00): wait for tomorrow.
                db.habits().updateSession(sess.copy(lastRemindedAt = nowMs, nextRemindAt = null))
            } else if (!remindedToday && nowMs >= scheduled) {
                val follow = if (type == HabitType.EXERCISE) Limits.EXERCISE_FOLLOWUP_MINUTES else Limits.READING_FOLLOWUP_MINUTES
                db.habits().updateSession(sess.copy(lastRemindedAt = nowMs, nextRemindAt = nowMs + follow.minutes.inWholeMilliseconds))
                out += sessionNotice(sess, type)
            } else if (remindedToday && sess.nextRemindAt != null && nowMs >= sess.nextRemindAt) {
                db.habits().updateSession(sess.copy(nextRemindAt = null))
                out += sessionNotice(sess, type)
            }
        }
    }

    private fun sessionNotice(sess: HabitSessionEntity, type: HabitType): Notice =
        Notice(
            "session-${sess.id}",
            Message.HabitReminder(type, sess.name, sess.durationMinutes),
            sessionId = sess.id,
        )

    private suspend fun pomodoro(now: Instant, out: MutableList<Notice>) {
        val p = db.habits().pomodoro() ?: return
        if (p.pausedAt != null) return
        val nowMs = now.toEpochMilliseconds()
        when (PomodoroPhase.valueOf(p.phase)) {
            PomodoroPhase.FOCUS -> if (nowMs >= p.phaseStartedAt + Limits.POMODORO_FOCUS_MINUTES.minutes.inWholeMilliseconds) {
                if (p.currentBlock >= p.totalBlocks) {
                    db.habits().updatePomodoro(p.copy(phase = PomodoroPhase.DONE.name, phaseStartedAt = nowMs))
                    log.record(ProgressKind.POMODORO, "", now, amount = p.totalBlocks)
                    out += Notice("pomodoro", Message.PomodoroDone(p.totalBlocks))
                } else {
                    db.habits().updatePomodoro(p.copy(phase = PomodoroPhase.BREAK.name, phaseStartedAt = nowMs))
                    out += Notice("pomodoro", Message.PomodoroBreak(p.currentBlock, p.totalBlocks, Limits.POMODORO_BREAK_MINUTES))
                }
            }
            PomodoroPhase.BREAK -> if (nowMs >= p.phaseStartedAt + Limits.POMODORO_BREAK_MINUTES.minutes.inWholeMilliseconds) {
                val next = p.currentBlock + 1
                db.habits().updatePomodoro(p.copy(phase = PomodoroPhase.WAITING.name, currentBlock = next, phaseStartedAt = nowMs))
                out += Notice("pomodoro", Message.PomodoroNext(next, p.totalBlocks))
            }
            PomodoroPhase.WAITING, PomodoroPhase.DONE -> Unit
        }
    }

    // ── Next wake-up ─────────────────────────────────────────────────────────

    /** Earliest instant when [tick] has something to do. Never earlier than now + 30 s. */
    suspend fun nextWakeAt(now: Instant = clock.now()): Instant {
        val s = settings.get()
        val tz = clock.zone()
        val candidates = mutableListOf<Instant>()
        fun quiet(at: Instant) = Rules.pushOutOfSleep(at, tz, s.sleepStartHour, s.sleepEndHour)

        db.tasks().nextUnremindedDue()?.let { candidates += quiet(Instant.fromEpochMilliseconds(it)) }
        for (t in db.tasks().nagCandidates(s.maxNags)) {
            val reminded = t.remindedAt ?: continue
            val rec = Recurrence.valueOf(t.recurrence)
            candidates += quiet(Instant.fromEpochMilliseconds(reminded) + Rules.nagIntervalMinutes(rec, s).minutes)
        }
        db.habits().hydration()?.let { h ->
            if (h.dailyGoal > 0) h.nextRemindAt?.let { candidates += quiet(Instant.fromEpochMilliseconds(it)) }
        }
        val todayStart = Rules.startOfDay(now, tz).toEpochMilliseconds()
        for (sess in db.habits().sessions()) {
            val started = sess.startedAt
            if (sess.pausedAt != null) {
                Rules.parseHHMM(sess.time)?.let { candidates += Rules.nextDailyAt(now, tz, it.hour, it.minute) }
                continue
            }
            if (started != null) {
                candidates += Instant.fromEpochMilliseconds(started) + sess.durationMinutes.minutes
                continue
            }
            if (!sess.enabled) continue
            val time = Rules.parseHHMM(sess.time) ?: continue
            val doneToday = (sess.lastCompletedAt ?: 0) >= todayStart
            val remindedToday = (sess.lastRemindedAt ?: 0) >= todayStart
            if (!doneToday && remindedToday && sess.nextRemindAt != null) candidates += Instant.fromEpochMilliseconds(sess.nextRemindAt)
            candidates += if (!doneToday && !remindedToday) Rules.todayAt(now, tz, time.hour, time.minute)
            else Rules.nextDailyAt(now, tz, time.hour, time.minute)
        }
        db.habits().pomodoro()?.takeIf { it.pausedAt == null }?.let { p ->
            when (PomodoroPhase.valueOf(p.phase)) {
                PomodoroPhase.FOCUS -> candidates += Instant.fromEpochMilliseconds(p.phaseStartedAt) + Limits.POMODORO_FOCUS_MINUTES.minutes
                PomodoroPhase.BREAK -> candidates += Instant.fromEpochMilliseconds(p.phaseStartedAt) + Limits.POMODORO_BREAK_MINUTES.minutes
                else -> Unit
            }
        }
        candidates += Rules.nextDailyAt(now, tz, 0, 0)
        candidates += Rules.nextDailyAt(now, tz, s.sleepEndHour, 0)
        candidates += Rules.nextDailyAt(now, tz, s.sleepStartHour, 0)
        candidates += Rules.nextDailyAt(now, tz, s.reminderHour, s.reminderMinute)
        candidates += Rules.nextDailyAt(now, tz, 9, 0)

        val floor = now + 30.seconds
        return candidates.minOrNull()?.let { if (it < floor) floor else it } ?: floor
    }

    companion object {
        const val M_RESET = "job.reset"
        const val M_HISTORY = "job.historyRebuilt"
        const val M_GOOD_MORNING = "job.goodMorning"
        const val M_SUMMARY = "job.summary"
        const val M_MORNING_NAG = "job.morningNag"
        const val M_GOOD_NIGHT = "job.goodNight"
        const val M_WEEKLY = "job.weekly"
    }
}
