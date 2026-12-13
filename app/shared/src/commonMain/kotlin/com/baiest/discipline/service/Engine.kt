package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.StatsEntity
import com.baiest.discipline.data.tx
import com.baiest.discipline.domain.Copy
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.Notice
import com.baiest.discipline.domain.NoticeKind
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.domain.Rules
import com.baiest.discipline.domain.Settings
import com.baiest.discipline.domain.TaskStatus
import kotlinx.datetime.DayOfWeek
import kotlinx.datetime.Instant
import kotlinx.datetime.TimeZone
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
    private val ledger: Ledger,
    private val settings: SettingsService,
    private val habits: HabitService,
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
        if (lastReset == null) settings.setMarker(M_RESET, today)
        else if (lastReset != today) {
            dailyReset(now, tz)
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
            out += Notice("good-morning", "Discipline", Copy.goodMorning(name, openTodayCount(now, tz)), NoticeKind.GOOD_MORNING)
        }
        once(M_SUMMARY, s.reminderHour, s.reminderMinute, 3.hours) {
            out += Notice("summary", "Misiones de hoy", Copy.dailySummary(openTodayCount(now, tz)), NoticeKind.DAILY_SUMMARY)
        }
        // Recurring morning nag: restart the nag cycle of stalled recurring tasks.
        once(M_MORNING_NAG, s.reminderHour, s.reminderMinute, 12.hours) {
            if (!Rules.inSleepWindow(now, tz, s.sleepStartHour, s.sleepEndHour)) {
                db.tasks().stalledRecurring(now.toEpochMilliseconds()).forEach { t ->
                    db.tasks().update(t.copy(remindedAt = now.toEpochMilliseconds(), nagCount = 0, updatedAt = now.toEpochMilliseconds()))
                    out += Notice("task-${t.id}", t.title, Copy.morningNag(name, t.title), NoticeKind.MORNING_NAG, taskId = t.id)
                }
            }
        }
        once(M_GOOD_NIGHT, s.sleepStartHour, 0, 2.hours) {
            val start = Rules.startOfDay(now, tz).toEpochMilliseconds()
            val pts = db.progress().netPointsBetween(start, now.toEpochMilliseconds() + 1)
            out += Notice("good-night", "Discipline", Copy.goodNight(name, openTodayCount(now, tz), pts), NoticeKind.GOOD_NIGHT)
        }
        if (now.toLocalDateTime(tz).dayOfWeek == DayOfWeek.SUNDAY) {
            once(M_WEEKLY, 9, 0, 6.hours) {
                val to = now.toEpochMilliseconds() + 1
                val from = (now - 7.days).toEpochMilliseconds()
                val xp = db.progress().netPointsBetween(from, to)
                val done = (db.progress().countKindBetween(ProgressKind.TASK.name, from, to) -
                    db.progress().countKindBetween(ProgressKind.UNDO.name, from, to)).coerceAtLeast(0)
                val streak = db.stats().get()?.streak ?: 0
                out += Notice("weekly", "Reporte semanal", Copy.weeklyReport(xp, streak, done, openTodayCount(now, tz)), NoticeKind.WEEKLY_REPORT)
            }
        }
    }

    private suspend fun openTodayCount(now: Instant, tz: TimeZone): Int =
        db.tasks().openForDay(Rules.startOfDay(now, tz).toEpochMilliseconds(), Rules.endOfDay(now, tz).toEpochMilliseconds()).size

    /**
     * Port of jobs/reset.go for the day that just ended:
     * penalise past-due pending tasks, update the streak, revive overdue + failed recurring tasks.
     */
    internal suspend fun dailyReset(now: Instant, tz: TimeZone) {
        val todayStart = Rules.startOfDay(now, tz)
        val yesterdayStart = todayStart - 1.days
        val nowMs = now.toEpochMilliseconds()

        // 1. Pending tasks that were due before today become overdue, with a penalty.
        val newlyOverdue = db.tasks().pendingPastDue(todayStart.toEpochMilliseconds())
        for (t in newlyOverdue) {
            db.tasks().update(t.copy(status = TaskStatus.OVERDUE.name, updatedAt = nowMs))
            ledger.award(ProgressKind.PENALTY, -Rules.overduePenalty(t.points), "Vencida: ${t.title}", now, t.id)
        }
        // Tasks the nag job marked overdue yesterday count for the streak but are not penalised again.
        val nagOverdue = db.tasks().revivable().count {
            it.status == TaskStatus.OVERDUE.name && it.updatedAt >= yesterdayStart.toEpochMilliseconds() &&
                newlyOverdue.none { n -> n.id == it.id }
        }
        val overdue = newlyOverdue.size + nagOverdue

        // 2. Completions yesterday (undo rows cancel completions).
        val from = yesterdayStart.toEpochMilliseconds()
        val to = todayStart.toEpochMilliseconds()
        val completed = (db.progress().countKindBetween(ProgressKind.TASK.name, from, to) -
            db.progress().countKindBetween(ProgressKind.UNDO.name, from, to)).coerceAtLeast(0)

        // 3. Streak.
        val stats = db.stats().get() ?: StatsEntity()
        val streak = Rules.streakAfterReset(stats.streak, completed, overdue)
        db.stats().upsert(stats.copy(streak = streak, bestStreak = maxOf(stats.bestStreak, streak)))

        // 4. Revive: overdue tasks and failed recurring tasks return to pending.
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
            out += Notice("task-${t.id}", t.title, Copy.taskDue(t.title, t.points), NoticeKind.TASK_REMINDER, taskId = t.id)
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
                out += Notice("task-${t.id}", t.title, Copy.taskOverdue(s.name, t.title), NoticeKind.TASK_OVERDUE, taskId = t.id)
            } else {
                db.tasks().update(t.copy(nagCount = t.nagCount + 1, remindedAt = nowMs, updatedAt = nowMs))
                val level = Rules.nagLevel(t.nagCount, s.maxNags)
                out += Notice("task-${t.id}", t.title, Copy.scolding(level, s.name, t.title), NoticeKind.TASK_NAG, taskId = t.id)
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
        if (count < h.dailyGoal) out += Notice("water", "Agua", Copy.hydration(count, h.dailyGoal), NoticeKind.HYDRATION)
    }

    private suspend fun sessions(now: Instant, tz: TimeZone, out: MutableList<Notice>) {
        val todayStart = Rules.startOfDay(now, tz).toEpochMilliseconds()
        val nowMs = now.toEpochMilliseconds()
        for (sess in db.habits().sessions()) {
            val type = HabitType.valueOf(sess.type)
            // Auto-complete running sessions whose duration elapsed.
            val started = sess.startedAt
            if (started != null) {
                if (nowMs >= started + sess.durationMinutes.minutes.inWholeMilliseconds) {
                    val pts = habits.completeSessionInTx(sess, now)
                    val label = if (type == HabitType.EXERCISE) "Entrenamiento" else "Lectura"
                    out += Notice("session-${sess.id}", label, Copy.habitDone(label, sess.durationMinutes, pts), NoticeKind.HABIT_DONE, sessionId = sess.id)
                }
                continue
            }
            if (!sess.enabled) continue
            if ((sess.lastCompletedAt ?: 0) >= todayStart) continue
            val time = Rules.parseHHMM(sess.time) ?: continue
            val scheduled = Rules.todayAt(now, tz, time.hour, time.minute).toEpochMilliseconds()
            val remindedToday = (sess.lastRemindedAt ?: 0) >= todayStart
            if (!remindedToday && nowMs >= scheduled) {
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
        if (type == HabitType.EXERCISE)
            Notice("session-${sess.id}", "Ejercicio", Copy.exerciseReminder(sess.name, sess.durationMinutes), NoticeKind.EXERCISE, sessionId = sess.id)
        else
            Notice("session-${sess.id}", "Lectura", Copy.readingReminder(sess.name, sess.durationMinutes), NoticeKind.READING, sessionId = sess.id)

    private suspend fun pomodoro(now: Instant, out: MutableList<Notice>) {
        val p = db.habits().pomodoro() ?: return
        val nowMs = now.toEpochMilliseconds()
        when (PomodoroPhase.valueOf(p.phase)) {
            PomodoroPhase.FOCUS -> if (nowMs >= p.phaseStartedAt + Limits.POMODORO_FOCUS_MINUTES.minutes.inWholeMilliseconds) {
                if (p.currentBlock >= p.totalBlocks) {
                    val pts = p.totalBlocks * Limits.POMODORO_POINTS_PER_BLOCK
                    db.habits().updatePomodoro(p.copy(phase = PomodoroPhase.DONE.name, phaseStartedAt = nowMs))
                    ledger.award(ProgressKind.POMODORO, pts, "Pomodoro: ${p.totalBlocks} bloques", now)
                    out += Notice("pomodoro", "Pomodoro", Copy.pomodoroDone(p.totalBlocks, pts), NoticeKind.POMODORO_DONE)
                } else {
                    db.habits().updatePomodoro(p.copy(phase = PomodoroPhase.BREAK.name, phaseStartedAt = nowMs))
                    out += Notice("pomodoro", "Pomodoro", Copy.pomodoroBreak(p.currentBlock, p.totalBlocks), NoticeKind.POMODORO_BREAK)
                }
            }
            PomodoroPhase.BREAK -> if (nowMs >= p.phaseStartedAt + Limits.POMODORO_BREAK_MINUTES.minutes.inWholeMilliseconds) {
                val next = p.currentBlock + 1
                db.habits().updatePomodoro(p.copy(phase = PomodoroPhase.WAITING.name, currentBlock = next, phaseStartedAt = nowMs))
                out += Notice("pomodoro", "Pomodoro", Copy.pomodoroNext(next, p.totalBlocks), NoticeKind.POMODORO_NEXT)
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
        db.habits().pomodoro()?.let { p ->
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
        const val M_GOOD_MORNING = "job.goodMorning"
        const val M_SUMMARY = "job.summary"
        const val M_MORNING_NAG = "job.morningNag"
        const val M_GOOD_NIGHT = "job.goodNight"
        const val M_WEEKLY = "job.weekly"
    }
}
