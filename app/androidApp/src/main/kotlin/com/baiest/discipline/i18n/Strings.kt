package com.baiest.discipline.i18n

import android.content.Context
import androidx.annotation.ArrayRes
import com.baiest.discipline.R
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.Message
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.domain.ValidationError
import kotlin.math.absoluteValue

/**
 * The only place that turns shared-module values into user-facing text.
 * Always resolves against the current locale's resources, so adding `values-xx/strings.xml`
 * translates everything without code changes.
 */
class Strings(private val context: Context) {
    private val res get() = context.resources

    fun title(m: Message): String = when (m) {
        is Message.TaskDue -> m.title
        is Message.TaskNag -> m.title
        is Message.TaskOverdue -> m.title
        is Message.MorningNag -> m.title
        is Message.GoodMorning, is Message.GoodNight -> res.getString(R.string.app_name)
        is Message.DailySummary -> res.getString(R.string.title_today_missions)
        is Message.WeeklyReport -> res.getString(R.string.title_weekly_report)
        is Message.Hydration -> res.getString(R.string.habit_water)
        is Message.HabitReminder -> habit(m.type)
        is Message.HabitDone -> if (m.type == HabitType.EXERCISE) res.getString(R.string.title_training) else habit(m.type)
        is Message.PomodoroBreak, is Message.PomodoroNext, is Message.PomodoroDone -> res.getString(R.string.habit_pomodoro)
    }

    fun body(m: Message): String = when (m) {
        is Message.TaskDue -> res.getString(R.string.task_due, m.title, m.points)
        is Message.TaskNag -> variant(nagArray(m.level), m.variant, name(m.name), m.title)
        is Message.TaskOverdue -> variant(R.array.task_overdue, m.variant, name(m.name), m.title)
        is Message.MorningNag -> variant(R.array.morning_nag, m.variant, name(m.name), m.title)
        is Message.GoodMorning ->
            if (m.pending > 0) variant(R.array.morning_with_tasks, m.variant, name(m.name), missions(m.pending))
            else variant(R.array.morning_no_tasks, m.variant, name(m.name))
        is Message.GoodNight -> when {
            m.pending > 0 -> variant(R.array.night_with_pending, m.variant, name(m.name), missions(m.pending), m.todayPoints)
            m.todayPoints > 0 -> variant(R.array.night_no_pending, m.variant, name(m.name), "", m.todayPoints)
            else -> variant(R.array.night_nothing, m.variant, name(m.name))
        }
        is Message.DailySummary ->
            if (m.pending == 0) res.getString(R.string.summary_none) else res.getString(R.string.summary_some, missions(m.pending))
        is Message.WeeklyReport -> res.getString(
            R.string.weekly_report, m.weekXp, res.getQuantityString(R.plurals.days_count, m.streak, m.streak), m.done, m.pending,
        )
        is Message.Hydration -> res.getString(R.string.hydration_reminder, m.glass, m.goal)
        is Message.HabitReminder -> res.getString(
            if (m.type == HabitType.EXERCISE) R.string.exercise_reminder else R.string.reading_reminder,
            m.sessionName, m.minutes, m.points,
        )
        is Message.HabitDone -> res.getString(R.string.habit_done, habit(m.type), m.minutes, m.points)
        is Message.PomodoroBreak -> res.getString(R.string.pomodoro_break, m.block, m.total, m.breakMinutes)
        is Message.PomodoroNext -> res.getString(R.string.pomodoro_next, m.block, m.total)
        is Message.PomodoroDone -> res.getString(R.string.pomodoro_done, m.blocks, m.points)
    }

    /** What the voice says: a natural sentence, no emojis or "XP" jargon ("Es hora de tomar agua…"). */
    fun spoken(m: Message): String {
        val text = when (m) {
            is Message.TaskDue -> res.getString(R.string.speech_task_due, m.title)
            is Message.Hydration -> res.getString(R.string.speech_water, m.glass, m.goal)
            is Message.HabitReminder -> res.getString(
                if (m.type == HabitType.EXERCISE) R.string.speech_exercise else R.string.speech_reading, m.sessionName, m.minutes,
            )
            is Message.HabitDone -> res.getString(R.string.speech_habit_done, m.points)
            is Message.PomodoroBreak -> res.getString(R.string.speech_pomodoro_break, m.breakMinutes)
            is Message.PomodoroNext -> res.getString(R.string.speech_pomodoro_next, m.block)
            is Message.PomodoroDone -> res.getString(R.string.speech_pomodoro_done, m.points)
            else -> body(m)
        }
        return speakable(text)
    }

    private fun speakable(text: String): String = text
        .replace(Regex("""\+(\d+) XP""")) { res.getString(R.string.speech_points, it.groupValues[1].toInt()) }
        .replace(Regex("""[\p{So}\p{Sk}\uFE0F\u200D]"""), "")
        .replace("·", ",")
        .replace(Regex("""\s+"""), " ")
        .trim()

    fun recurrence(r: Recurrence): String = res.getString(
        when (r) {
            Recurrence.NONE -> R.string.recurrence_none
            Recurrence.DAILY -> R.string.recurrence_daily
            Recurrence.WEEKLY -> R.string.recurrence_weekly
            Recurrence.BIWEEKLY -> R.string.recurrence_biweekly
            Recurrence.MONTHLY -> R.string.recurrence_monthly
        }
    )

    fun habit(type: HabitType): String =
        res.getString(if (type == HabitType.EXERCISE) R.string.habit_exercise else R.string.habit_reading)

    fun error(e: ValidationError): String = when (e) {
        ValidationError.EMPTY_TITLE -> res.getString(R.string.error_empty_title)
        ValidationError.POINTS_OUT_OF_RANGE ->
            res.getString(R.string.error_points_out_of_range, Limits.MIN_TASK_POINTS, Limits.MAX_TASK_POINTS)
        ValidationError.WATER_GOAL_OUT_OF_RANGE -> res.getString(R.string.error_water_goal_out_of_range)
        ValidationError.INVALID_TIME -> res.getString(R.string.error_invalid_time)
        ValidationError.DURATION_OUT_OF_RANGE -> res.getString(R.string.error_duration_out_of_range)
        ValidationError.POMODORO_TOO_SHORT -> res.getString(R.string.error_pomodoro_too_short, Limits.POMODORO_FOCUS_MINUTES)
    }

    /** Localized achievement title; unknown ids fall back to the id so a new achievement never crashes. */
    fun achievement(id: String): String = when (id) {
        "streak7" -> res.getString(R.string.achievement_streak7)
        "streak30" -> res.getString(R.string.achievement_streak30)
        "xp1000" -> res.getString(R.string.achievement_xp1000)
        "tasks20" -> res.getString(R.string.achievement_tasks20)
        "hydrated" -> res.getString(R.string.achievement_hydrated)
        "chest" -> res.getString(R.string.achievement_chest)
        else -> id
    }

    fun celebration(variant: Int = Message.randomVariant()): String = variant(R.array.celebrations, variant)

    fun waterLogged(count: Int, goal: Int, points: Int, goalReached: Boolean): String = when {
        goalReached -> res.getString(R.string.feedback_water_goal, count, goal, points)
        goal > 0 -> res.getString(R.string.feedback_water_progress, count, goal, points)
        else -> res.getString(R.string.feedback_water_count, count, points)
    }

    fun speechSample(): String = res.getString(R.string.speech_sample)

    fun sessionDeleted(): String = res.getString(R.string.snack_session_deleted)
    fun sessionStarted(): String = res.getString(R.string.snack_session_started)
    fun sessionFinished(points: Int): String = res.getString(R.string.snack_session_finished, points)
    fun sessionSkipped(): String = res.getString(R.string.snack_session_skipped)

    private fun missions(n: Int) = res.getQuantityString(R.plurals.missions_count, n, n)

    private fun name(raw: String) = raw.ifBlank { res.getString(R.string.default_player_name) }

    private fun nagArray(level: Int) = when (level) {
        0 -> R.array.nag_gentle
        1 -> R.array.nag_pressure
        2 -> R.array.nag_aggressive
        else -> R.array.nag_savage
    }

    private fun variant(@ArrayRes array: Int, variant: Int, vararg args: Any): String {
        val options = res.getStringArray(array)
        return options[variant.absoluteValue % options.size].format(*args)
    }
}
