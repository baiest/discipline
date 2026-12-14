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

/** Why points changed. Stored on every progress row so stats never parse descriptions. */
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

data class LevelInfo(val level: Int, val xpInLevel: Int, val xpForNext: Int) {
    val progress: Float get() = if (xpForNext == 0) 0f else xpInLevel.toFloat() / xpForNext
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
    const val MIN_TASK_POINTS = 1
    const val MAX_TASK_POINTS = 10_000
    const val SNOOZE_MINUTES = 5
    const val WATER_POINTS = 2
    const val WATER_GOAL_BONUS = 10
    const val EXERCISE_POINTS = 10
    const val READING_POINTS = 10
    const val EXERCISE_FOLLOWUP_MINUTES = 15
    const val READING_FOLLOWUP_MINUTES = 20
    const val READING_DURATION_MINUTES = 30
    const val POMODORO_FOCUS_MINUTES = 25
    const val POMODORO_BREAK_MINUTES = 5
    const val POMODORO_POINTS_PER_BLOCK = 5
    const val WATER_SNOOZE_MINUTES = 10
    const val DAILY_CHEST_BONUS = 50
    /** A session reminder more than this late (phone off, or created after its time) is skipped for the day. */
    const val SESSION_LATE_GRACE_MINUTES = 60
}
