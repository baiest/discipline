package com.baiest.discipline.domain

/** Lifecycle of a task. Mirrors the Go bot's statuses. */
enum class TaskStatus { PENDING, DONE, OVERDUE, FAILED }

/** How often a task repeats after completion. */
enum class Recurrence {
    NONE, DAILY, WEEKLY, BIWEEKLY, MONTHLY;

    val isRecurring: Boolean get() = this != NONE

    /** Weekly/biweekly/monthly nag on the long interval; one-off and daily on the short one. */
    val usesLongNagInterval: Boolean get() = this == WEEKLY || this == BIWEEKLY || this == MONTHLY
}

/**
 * What a progress row records, so stats never parse descriptions. WATER_BONUS marks the day the water
 * goal was reached. PENALTY and CHEST are only read from the XP era; nothing writes them anymore.
 */
enum class ProgressKind { TASK, UNDO, PENALTY, WATER, WATER_BONUS, EXERCISE, READING, POMODORO, CHEST }

enum class HabitType { EXERCISE, READING }

enum class PomodoroPhase { WAITING, FOCUS, BREAK, DONE }

/** User-tunable settings, persisted in the meta table. */
data class Settings(
    val name: String = "",
    val sleepStartHour: Int = 22,
    val sleepEndHour: Int = 7,
    val reminderHour: Int = 8,
    val reminderMinute: Int = 0,
    val nagAfterMinutes: Int = 15,
    val maxNags: Int = 3,
    val recurringNagIntervalMinutes: Int = 60,
    val undoMinutes: Int = 2,
)

/**
 * How much of a day's plan got done. Every task, session and the water goal weigh 1;
 * water counts partially, hence the fractional [done].
 */
data class DayScore(val done: Double, val total: Int) {
    /** 0..1; 0 when nothing was planned. */
    val fraction: Double get() = if (total == 0) 0.0 else (done / total).coerceIn(0.0, 1.0)
    val percent: Int get() = (fraction * 100 + EPSILON).toInt()
    /** Items fully done. */
    val completed: Int get() = (done + EPSILON).toInt()
    val isFulfilled: Boolean get() = total > 0 && fraction >= FULFILLED - EPSILON
    val isComplete: Boolean get() = total > 0 && done >= total - EPSILON

    companion object {
        /** Share of the plan that makes a day count. */
        const val FULFILLED = 0.8
        private const val EPSILON = 1e-6
        val EMPTY = DayScore(0.0, 0)
    }
}

/** A notification the platform layer should show. */
data class Notice(
    val key: String,
    val message: Message,
    val taskId: Long? = null,
    val sessionId: Long? = null,
) {
    val kind: NoticeKind get() = message.kind
}

enum class NoticeKind {
    TASK_REMINDER, TASK_NAG, TASK_OVERDUE, MORNING_NAG,
    DAILY_SUMMARY, GOOD_MORNING, GOOD_NIGHT, WEEKLY_REPORT,
    HYDRATION, EXERCISE, READING, HABIT_DONE,
    POMODORO_BREAK, POMODORO_NEXT, POMODORO_DONE,
}

object Limits {
    const val SNOOZE_MINUTES = 5
    const val EXERCISE_FOLLOWUP_MINUTES = 15
    const val READING_FOLLOWUP_MINUTES = 20
    const val READING_DURATION_MINUTES = 30
    const val POMODORO_FOCUS_MINUTES = 25
    const val POMODORO_BREAK_MINUTES = 5
    const val WATER_SNOOZE_MINUTES = 10
    /** A session reminder more than this late (phone off, or created after its time) is skipped for the day. */
    const val SESSION_LATE_GRACE_MINUTES = 60
}
