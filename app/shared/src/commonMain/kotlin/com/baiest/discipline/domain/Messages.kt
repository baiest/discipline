package com.baiest.discipline.domain

import kotlin.random.Random

/**
 * What a notification means, without any user-facing text. The shared module never builds
 * strings: each platform renders a [Message] with its own localized resources
 * (Android: the strings.xml files under res/values), so adding a language never touches this code.
 *
 * [variant] picks one phrasing among the alternatives a locale offers (index modulo their count),
 * so the same notice always renders the same way while different notices feel varied.
 */
sealed interface Message {
    val kind: NoticeKind

    data class TaskDue(val title: String) : Message {
        override val kind get() = NoticeKind.TASK_REMINDER
    }

    /** [level] 0 gentle · 1 pressure · 2 aggressive · 3 savage (see [Rules.nagLevel]). */
    data class TaskNag(val level: Int, val name: String, val title: String, val variant: Int = randomVariant()) : Message {
        override val kind get() = NoticeKind.TASK_NAG
    }

    data class TaskOverdue(val name: String, val title: String, val variant: Int = randomVariant()) : Message {
        override val kind get() = NoticeKind.TASK_OVERDUE
    }

    data class MorningNag(val name: String, val title: String, val variant: Int = randomVariant()) : Message {
        override val kind get() = NoticeKind.MORNING_NAG
    }

    data class GoodMorning(val name: String, val pending: Int, val variant: Int = randomVariant()) : Message {
        override val kind get() = NoticeKind.GOOD_MORNING
    }

    /** [percent] of today's plan that got done. */
    data class GoodNight(val name: String, val pending: Int, val percent: Int, val variant: Int = randomVariant()) : Message {
        override val kind get() = NoticeKind.GOOD_NIGHT
    }

    data class DailySummary(val pending: Int) : Message {
        override val kind get() = NoticeKind.DAILY_SUMMARY
    }

    /** [percent] is the average of the last 7 finished days. */
    data class WeeklyReport(val percent: Int, val streak: Int, val done: Int, val pending: Int) : Message {
        override val kind get() = NoticeKind.WEEKLY_REPORT
    }

    /** [glass] is the 1-based glass the user is about to drink. */
    data class Hydration(val glass: Int, val goal: Int) : Message {
        override val kind get() = NoticeKind.HYDRATION
    }

    data class HabitReminder(val type: HabitType, val sessionName: String, val minutes: Int) : Message {
        override val kind get() = if (type == HabitType.EXERCISE) NoticeKind.EXERCISE else NoticeKind.READING
    }

    data class HabitDone(val type: HabitType, val minutes: Int) : Message {
        override val kind get() = NoticeKind.HABIT_DONE
    }

    data class PomodoroBreak(val block: Int, val total: Int, val breakMinutes: Int) : Message {
        override val kind get() = NoticeKind.POMODORO_BREAK
    }

    data class PomodoroNext(val block: Int, val total: Int) : Message {
        override val kind get() = NoticeKind.POMODORO_NEXT
    }

    data class PomodoroDone(val blocks: Int) : Message {
        override val kind get() = NoticeKind.POMODORO_DONE
    }

    companion object {
        fun randomVariant(): Int = Random.nextInt(0, Int.MAX_VALUE)
    }
}

/** Validation failures as codes; the UI maps each one to a localized message. */
enum class ValidationError {
    EMPTY_TITLE,
    WATER_GOAL_OUT_OF_RANGE,
    INVALID_TIME,
    DURATION_OUT_OF_RANGE,
    POMODORO_TOO_SHORT,
}

class ValidationException(val error: ValidationError) : IllegalArgumentException(error.name)

/** Like [require], but throws a [ValidationException] the UI can translate. */
fun validate(condition: Boolean, error: ValidationError) {
    if (!condition) throw ValidationException(error)
}
