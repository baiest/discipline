package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.ProgressEntity
import com.baiest.discipline.domain.LevelInfo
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

data class DayXp(val date: LocalDate, val xp: Int, val isToday: Boolean)

/** [id] is stable; the platform maps it to a localized title. */
data class Achievement(val id: String, val emoji: String, val unlocked: Boolean)

data class ProgressSummary(
    val points: Int,
    val lifetimeXp: Int,
    val level: LevelInfo,
    val streak: Int,
    val bestStreak: Int,
    val todayXp: Int,
    val week: List<DayXp>,
    val tasksDoneWeek: Int,
    val glassesWeek: Int,
    val exerciseWeek: Int,
    val readingWeek: Int,
    val pomodoroBlocksWeek: Int,
    val achievements: List<Achievement>,
)

class StatsService(private val db: AppDatabase, private val clock: AppClock) {

    /** Live summary of the last 7 local days. */
    fun observeSummary(): Flow<ProgressSummary> {
        val now = clock.now()
        val tz = clock.zone()
        val today = Rules.localDate(now, tz)
        val weekStart = today.minus(6, DateTimeUnit.DAY).atStartOfDayIn(tz)
        return combine(db.stats().observe(), db.progress().observeSince(weekStart.toEpochMilliseconds())) { s, rows ->
            val stats = s ?: com.baiest.discipline.data.StatsEntity()
            val byDay = rows.groupBy { Instant.fromEpochMilliseconds(it.createdAt).toLocalDateTime(tz).date }
            val week = (6 downTo 0).map { back ->
                val d = today.minus(back, DateTimeUnit.DAY)
                DayXp(d, byDay[d].orEmpty().sumOf { it.points }, d == today)
            }
            fun count(kind: ProgressKind) = rows.count { it.kind == kind.name }
            val tasksDone = (count(ProgressKind.TASK) - count(ProgressKind.UNDO)).coerceAtLeast(0)
            ProgressSummary(
                points = stats.points,
                lifetimeXp = stats.lifetimeXp,
                level = Rules.level(stats.lifetimeXp),
                streak = stats.streak,
                bestStreak = stats.bestStreak,
                todayXp = week.last().xp,
                week = week,
                tasksDoneWeek = tasksDone,
                glassesWeek = count(ProgressKind.WATER),
                exerciseWeek = count(ProgressKind.EXERCISE),
                readingWeek = count(ProgressKind.READING),
                pomodoroBlocksWeek = rows.filter { it.kind == ProgressKind.POMODORO.name }.sumOf { pomodoroBlocks(it) },
                achievements = achievements(stats.bestStreak, stats.lifetimeXp, tasksDone, rows),
            )
        }
    }

    private fun pomodoroBlocks(p: ProgressEntity): Int = p.points / com.baiest.discipline.domain.Limits.POMODORO_POINTS_PER_BLOCK

    private fun achievements(bestStreak: Int, xp: Int, tasksWeek: Int, rows: List<ProgressEntity>): List<Achievement> = listOf(
        Achievement("streak7", "🔥", bestStreak >= 7),
        Achievement("streak30", "🏆", bestStreak >= 30),
        Achievement("xp1000", "⚡", xp >= 1000),
        Achievement("tasks20", "🎯", tasksWeek >= 20),
        Achievement("hydrated", "💧", rows.any { it.kind == ProgressKind.WATER_BONUS.name }),
        Achievement("chest", "🎁", rows.any { it.kind == ProgressKind.CHEST.name }),
    )
}
