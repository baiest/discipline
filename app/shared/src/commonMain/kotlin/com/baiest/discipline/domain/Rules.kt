package com.baiest.discipline.domain

import kotlinx.datetime.DateTimeUnit
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDate
import kotlinx.datetime.LocalDateTime
import kotlinx.datetime.LocalTime
import kotlinx.datetime.TimeZone
import kotlinx.datetime.atStartOfDayIn
import kotlinx.datetime.atTime
import kotlinx.datetime.plus
import kotlinx.datetime.toInstant
import kotlinx.datetime.toLocalDateTime
import kotlin.math.max
import kotlin.time.Duration.Companion.days
import kotlin.time.Duration.Companion.minutes

/**
 * Pure business rules ported from the Go bot (internal/services, internal/scheduler/jobs).
 * No I/O here, so everything is unit-testable.
 */
object Rules {

    /**
     * Next due date for a recurring task: same local time of day, advanced by the recurrence
     * step until it lands in the future. Starts from [now] when the task had no due date.
     */
    fun nextOccurrence(previousDue: Instant?, recurrence: Recurrence, now: Instant, tz: TimeZone): Instant {
        require(recurrence.isRecurring) { "nextOccurrence needs a recurring task" }
        val base = (previousDue ?: now).toLocalDateTime(tz)
        var date = base.date
        val time = base.time
        var candidate: Instant
        do {
            date = step(date, recurrence)
            candidate = date.atTime(time).toInstant(tz)
        } while (candidate <= now)
        return candidate
    }

    private fun step(date: LocalDate, recurrence: Recurrence): LocalDate = when (recurrence) {
        Recurrence.DAILY -> date.plus(1, DateTimeUnit.DAY)
        Recurrence.WEEKLY -> date.plus(7, DateTimeUnit.DAY)
        Recurrence.BIWEEKLY -> date.plus(14, DateTimeUnit.DAY)
        Recurrence.MONTHLY -> date.plus(1, DateTimeUnit.MONTH)
        Recurrence.NONE -> error("not recurring")
    }

    /** Nag severity 0..3 from nagCount/maxNags (thresholds 0.25 / 0.5 / 0.75). */
    fun nagLevel(nagCount: Int, maxNags: Int): Int {
        if (maxNags <= 0) return 3
        val ratio = nagCount.toDouble() / maxNags
        return when {
            ratio < 0.25 -> 0
            ratio < 0.50 -> 1
            ratio < 0.75 -> 2
            else -> 3
        }
    }

    /** True when the local hour is inside the quiet window (wraps midnight when start > end). */
    fun inSleepWindow(now: Instant, tz: TimeZone, startHour: Int, endHour: Int): Boolean {
        val h = now.toLocalDateTime(tz).hour
        return if (startHour > endHour) h >= startHour || h < endHour
        else h in startHour until endHour
    }

    /** If [at] falls in the sleep window, move it to the next wake-up hour. */
    fun pushOutOfSleep(at: Instant, tz: TimeZone, startHour: Int, endHour: Int): Instant {
        if (!inSleepWindow(at, tz, startHour, endHour)) return at
        val local = at.toLocalDateTime(tz)
        val wakeToday = local.date.atTime(endHour, 0).toInstant(tz)
        return if (wakeToday > at) wakeToday else local.date.plus(1, DateTimeUnit.DAY).atTime(endHour, 0).toInstant(tz)
    }

    /** Streak once [day] ends: fulfilled days add one, the rest break it, days with no plan are neutral. */
    fun streakAfter(streak: Int, day: DayScore): Int = when {
        day.total == 0 -> streak
        day.isFulfilled -> streak + 1
        else -> 0
    }

    /** How far constancy moves towards each day's result. 7 fulfilled days from zero give ~40%, 30 give ~89%. */
    private const val CONSTANCY_STEP = 0.07

    private fun constancySteps(days: List<DayScore>): List<Double> =
        days.filter { it.total > 0 }.runningFold(0.0) { c, day ->
            // A fulfilled day gets full credit, so it can never lower the constancy.
            val credit = if (day.isFulfilled) 1.0 else day.fraction / DayScore.FULFILLED
            c + CONSTANCY_STEP * (credit - c)
        }

    /** 0..1 habit strength over [days] (oldest first): grows with every fulfilled day, dips a little on a bad one. */
    fun constancy(days: List<DayScore>): Double = constancySteps(days).last()

    /** Highest constancy ever reached over [days]. */
    fun peakConstancy(days: List<DayScore>): Double = constancySteps(days).max()

    /** Hydration reminder interval: 16 waking hours spread over the goal, clamped to 30–120 min. */
    fun hydrationIntervalMinutes(goal: Int): Int = (960 / goal.coerceAtLeast(1)).coerceIn(30, 120)

    /** Number of 25-minute pomodoro blocks for a requested duration (minimum 1). */
    fun pomodoroBlocks(minutes: Int): Int = max(1, minutes / Limits.POMODORO_FOCUS_MINUTES)

    /** Minutes to wait after the last reminder/nag before nagging again. */
    fun nagIntervalMinutes(recurrence: Recurrence, settings: Settings): Int =
        if (recurrence.usesLongNagInterval) settings.recurringNagIntervalMinutes else settings.nagAfterMinutes

    /** One-off tasks become overdue on the last nag; recurring tasks never do. */
    fun nagMakesOverdue(recurrence: Recurrence, nagCount: Int, maxNags: Int): Boolean =
        recurrence == Recurrence.NONE && nagCount >= maxNags - 1

    fun startOfDay(now: Instant, tz: TimeZone): Instant = now.toLocalDateTime(tz).date.atStartOfDayIn(tz)

    fun endOfDay(now: Instant, tz: TimeZone): Instant = startOfDay(now, tz).plus(1.days)

    fun localDate(now: Instant, tz: TimeZone): LocalDate = now.toLocalDateTime(tz).date

    /** Today's instant at HH:MM local. */
    fun todayAt(now: Instant, tz: TimeZone, hour: Int, minute: Int): Instant =
        localDate(now, tz).atTime(hour, minute).toInstant(tz)

    /** Next instant (strictly after [now]) whose local time is HH:MM. */
    fun nextDailyAt(now: Instant, tz: TimeZone, hour: Int, minute: Int): Instant {
        val today = todayAt(now, tz, hour, minute)
        return if (today > now) today else localDate(now, tz).plus(1, DateTimeUnit.DAY).atTime(hour, minute).toInstant(tz)
    }

    /** Parses "HH:MM"; returns null when malformed. */
    fun parseHHMM(value: String): LocalTime? {
        val parts = value.trim().split(":")
        if (parts.size != 2) return null
        val h = parts[0].toIntOrNull() ?: return null
        val m = parts[1].toIntOrNull() ?: return null
        if (h !in 0..23 || m !in 0..59) return null
        return LocalTime(h, m)
    }

    fun formatHHMM(instant: Instant, tz: TimeZone): String {
        val t = instant.toLocalDateTime(tz).time
        return "${t.hour.toString().padStart(2, '0')}:${t.minute.toString().padStart(2, '0')}"
    }

    fun minutesBetween(from: Instant, to: Instant): Long = (to - from).inWholeMinutes

    fun plusMinutes(at: Instant, minutes: Int): Instant = at.plus(minutes.minutes)

    fun LocalDateTime.isoDate(): String = date.toString()
}
