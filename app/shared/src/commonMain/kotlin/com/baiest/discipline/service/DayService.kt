package com.baiest.discipline.service

import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.DayEntity
import com.baiest.discipline.data.DayTaskCounts
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.HydrationEntity
import com.baiest.discipline.data.ProgressEntity
import com.baiest.discipline.domain.DayScore
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Rules
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.datetime.DateTimeUnit
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDate
import kotlinx.datetime.TimeZone
import kotlinx.datetime.atStartOfDayIn
import kotlinx.datetime.atTime
import kotlinx.datetime.minus
import kotlinx.datetime.plus
import kotlinx.datetime.toInstant
import kotlinx.datetime.toLocalDateTime

/** Measures each day: how much of what the user set out to do got done. */
class DayService(private val db: AppDatabase, private val clock: AppClock) {

    private class Window(val start: Long, val end: Long)

    private fun window(date: LocalDate, tz: TimeZone) = Window(
        date.atStartOfDayIn(tz).toEpochMilliseconds(),
        date.plus(1, DateTimeUnit.DAY).atStartOfDayIn(tz).toEpochMilliseconds(),
    )

    /** Live score of the current day. */
    fun observeToday(): Flow<DayScore> {
        val tz = clock.zone()
        val today = Rules.localDate(clock.now(), tz)
        val w = window(today, tz)
        return combine(
            db.tasks().observeDayCounts(w.start, w.end),
            db.progress().observeSince(w.start),
            db.habits().observeHydration(),
            db.habits().observeSessions(),
        ) { tasks, log, water, sessions -> compute(today, tz, tasks, log, water, sessions) }
    }

    suspend fun score(date: LocalDate): DayScore {
        val tz = clock.zone()
        val w = window(date, tz)
        return compute(
            date, tz,
            tasks = db.tasks().dayCounts(w.start, w.end),
            log = db.progress().between(w.start, w.end),
            water = db.habits().hydration(),
            sessions = db.habits().sessions(),
        )
    }

    private fun compute(
        date: LocalDate, tz: TimeZone, tasks: DayTaskCounts,
        log: List<ProgressEntity>, water: HydrationEntity?, sessions: List<HabitSessionEntity>,
    ): DayScore {
        // Sessions are matched by type + name: the log outlives the session row.
        val doneSessions = log.filter { it.kind in SESSION_KINDS }.map { it.kind to it.subject }.toSet()
        val plannedSessions = sessions.filter { s ->
            val time = Rules.parseHHMM(s.time)
            // One created after its time only starts counting the next day, like its reminders.
            s.enabled && time != null && s.createdAt <= date.atTime(time).toInstant(tz).toEpochMilliseconds()
        }.map { sessionKind(HabitType.valueOf(it.type)).name to it.name }.toSet()

        val goal = water?.dailyGoal ?: 0
        val waterDone = if (goal > 0) {
            (log.count { it.kind == ProgressKind.WATER.name }.toDouble() / goal).coerceAtMost(1.0)
        } else 0.0

        return DayScore(
            done = tasks.done + doneSessions.size + waterDone,
            total = tasks.done + tasks.unmet + (doneSessions + plannedSessions).size + if (goal > 0) 1 else 0,
        )
    }

    fun observeClosed(): Flow<List<DayEntity>> = db.days().observeAll()

    suspend fun closed(): List<DayEntity> = db.days().all()

    /** Freezes the score of [date]. Call inside a transaction, before tasks are rescheduled for the new day. */
    internal suspend fun close(date: LocalDate): DayScore {
        val score = score(date)
        db.days().upsert(DayEntity(date.toString(), score.done, score.total))
        return score
    }

    /**
     * Rebuilds days before [until] from the XP-era log: finished tasks, and midnight penalties as
     * tasks missed the day before. Tasks only, because unmet habits were never recorded.
     */
    internal suspend fun rebuildHistory(until: LocalDate) {
        val tz = clock.zone()
        val done = mutableMapOf<LocalDate, Int>()
        val missed = mutableMapOf<LocalDate, Int>()
        fun MutableMap<LocalDate, Int>.add(d: LocalDate, n: Int) { this[d] = (this[d] ?: 0) + n }
        for (row in db.progress().between(0, until.plus(1, DateTimeUnit.DAY).atStartOfDayIn(tz).toEpochMilliseconds())) {
            val date = Instant.fromEpochMilliseconds(row.createdAt).toLocalDateTime(tz).date
            when (row.kind) {
                ProgressKind.TASK.name -> done.add(date, 1)
                ProgressKind.UNDO.name -> done.add(date, -1)
                ProgressKind.PENALTY.name -> missed.add(date.minus(1, DateTimeUnit.DAY), 1)
            }
        }
        for (date in (done.keys + missed.keys).filter { it < until }) {
            val d = (done[date] ?: 0).coerceAtLeast(0)
            db.days().insertIfMissing(DayEntity(date.toString(), d.toDouble(), d + (missed[date] ?: 0)))
        }
    }

    companion object {
        private val SESSION_KINDS = setOf(ProgressKind.EXERCISE.name, ProgressKind.READING.name)

        fun sessionKind(type: HabitType): ProgressKind =
            if (type == HabitType.EXERCISE) ProgressKind.EXERCISE else ProgressKind.READING
    }
}

fun DayEntity.score(): DayScore = DayScore(done, total)
