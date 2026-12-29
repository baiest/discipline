package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.DayEntity
import com.baiest.discipline.data.ProgressEntity
import com.baiest.discipline.data.StatsEntity
import com.baiest.discipline.domain.DayScore
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Rules
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.datetime.DateTimeUnit
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDate
import kotlinx.datetime.atStartOfDayIn
import kotlinx.datetime.minus
import kotlinx.datetime.toLocalDateTime
import kotlin.math.roundToInt

data class DayProgress(val date: LocalDate, val score: DayScore, val isToday: Boolean)

/** The last 7 days against the 7 before them. */
data class Metric(val current: Int, val previous: Int)

/** [id] is stable; the platform maps it to a localized title. */
data class Achievement(val id: String, val emoji: String, val unlocked: Boolean)

data class ProgressSummary(
    /** 0..100, see [Rules.constancy]. */
    val constancy: Int,
    /** Points gained or lost against a week ago; null without a week of history. */
    val constancyDelta: Int?,
    val streak: Int,
    val bestStreak: Int,
    val today: DayScore,
    /** Last 7 days, oldest first, today last. */
    val week: List<DayProgress>,
    /** Average % fulfilled; null when nothing was planned in those days. */
    val weekPercent: Int?,
    val previousWeekPercent: Int?,
    val tasks: Metric,
    // Days with the habit done; null when the user does not track it.
    val waterDays: Metric?,
    val exerciseDays: Metric?,
    val readingDays: Metric?,
    val pomodoroBlocks: Metric?,
    val achievements: List<Achievement>,
)

class StatsService(private val db: AppDatabase, private val clock: AppClock, private val days: DayService) {

    fun observeSummary(): Flow<ProgressSummary> {
        val tz = clock.zone()
        val today = Rules.localDate(clock.now(), tz)
        val weekStart = today.minus(6, DateTimeUnit.DAY)
        val previousStart = today.minus(13, DateTimeUnit.DAY)
        val habits = combine(db.habits().observeHydration(), db.habits().observeSessions()) { w, s -> w to s }
        return combine(
            db.stats().observe(),
            db.progress().observeSince(previousStart.atStartOfDayIn(tz).toEpochMilliseconds()),
            days.observeClosed(),
            days.observeToday(),
            habits,
        ) { s, rows, allDays, todayScore, (water, sessions) ->
            val stats = s ?: StatsEntity()
            val closed = allDays.filter { it.date < today.toString() }
            val byDate = closed.associateBy { it.date }

            fun dateOf(p: ProgressEntity) = Instant.fromEpochMilliseconds(p.createdAt).toLocalDateTime(tz).date
            val (current, previous) = rows.partition { dateOf(it) >= weekStart }
            fun metric(measure: (List<ProgressEntity>) -> Int) = Metric(measure(current), measure(previous))
            fun daysWith(kind: ProgressKind) = metric { l -> l.filter { it.kind == kind.name }.distinctBy(::dateOf).size }
            fun Metric.orNull(tracked: Boolean) = takeIf { tracked || it.current > 0 || it.previous > 0 }
            fun tracks(type: HabitType) = sessions.any { it.enabled && it.type == type.name }

            // Today only shows up once it helps, so mornings never start with a drop.
            val constancy = maxOf(constancy(closed), Rules.constancy(closed.map { it.score() } + todayScore))
            val weekAgo = closed.filter { it.date <= today.minus(7, DateTimeUnit.DAY).toString() }
            val streak = stats.streak + if (todayScore.isFulfilled) 1 else 0
            val tasks = metric { l ->
                (l.count { it.kind == ProgressKind.TASK.name } - l.count { it.kind == ProgressKind.UNDO.name }).coerceAtLeast(0)
            }

            ProgressSummary(
                constancy = percent(constancy),
                constancyDelta = if (weekAgo.any { it.total > 0 }) percent(constancy) - percent(constancy(weekAgo)) else null,
                streak = streak,
                bestStreak = maxOf(stats.bestStreak, streak),
                today = todayScore,
                week = (6 downTo 0).map { back ->
                    val d = today.minus(back, DateTimeUnit.DAY)
                    DayProgress(d, if (back == 0) todayScore else byDate[d.toString()]?.score() ?: DayScore.EMPTY, back == 0)
                },
                weekPercent = averagePercent(closed.filter { it.date >= weekStart.toString() }.map { it.score() }, todayScore),
                previousWeekPercent = averagePercent(
                    closed.filter { it.date >= previousStart.toString() && it.date < weekStart.toString() }.map { it.score() },
                ),
                tasks = tasks,
                waterDays = daysWith(ProgressKind.WATER_BONUS).orNull((water?.dailyGoal ?: 0) > 0),
                exerciseDays = daysWith(ProgressKind.EXERCISE).orNull(tracks(HabitType.EXERCISE)),
                readingDays = daysWith(ProgressKind.READING).orNull(tracks(HabitType.READING)),
                pomodoroBlocks = metric { l -> l.filter { it.kind == ProgressKind.POMODORO.name }.sumOf { it.amount } }.orNull(false),
                achievements = listOf(
                    Achievement("streak7", "🔥", maxOf(stats.bestStreak, streak) >= 7),
                    Achievement("streak30", "🏆", maxOf(stats.bestStreak, streak) >= 30),
                    Achievement("constancy80", "📈", Rules.peakConstancy(closed.map { it.score() } + todayScore) >= 0.8),
                    Achievement("tasks20", "🎯", tasks.current >= 20),
                    Achievement("hydrated", "💧", rows.any { it.kind == ProgressKind.WATER_BONUS.name }),
                    Achievement("perfect_day", "🌟", todayScore.isComplete || closed.any { it.score().isComplete }),
                ),
            )
        }
    }

    private fun constancy(days: List<DayEntity>) = Rules.constancy(days.map { it.score() })

    companion object {
        private fun percent(fraction: Double) = (fraction * 100).roundToInt()

        /** Average of the days that had something planned. [today] joins only when it raises the average. */
        fun averagePercent(days: List<DayScore>, today: DayScore = DayScore.EMPTY): Int? {
            val closed = days.filter { it.total > 0 }.map { it.fraction }
            val withToday = if (today.total > 0) closed + today.fraction else closed
            if (withToday.isEmpty()) return null
            return percent(if (closed.isEmpty()) withToday.average() else maxOf(closed.average(), withToday.average()))
        }
    }
}
