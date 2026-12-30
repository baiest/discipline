package com.baiest.discipline.service

import androidx.room.Room
import androidx.sqlite.driver.bundled.BundledSQLiteDriver
import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.data.DayEntity
import com.baiest.discipline.data.ProgressEntity
import com.baiest.discipline.data.StatsEntity
import com.baiest.discipline.domain.DayScore
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.Message
import com.baiest.discipline.domain.NoticeKind
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.domain.ProgressKind
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.domain.TaskStatus
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDateTime
import kotlinx.datetime.TimeZone
import kotlinx.datetime.toInstant
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlin.time.Duration
import kotlin.time.Duration.Companion.days
import kotlin.time.Duration.Companion.minutes

class FakeClock(var current: Instant, private val tz: TimeZone) : AppClock {
    override fun now() = current
    override fun zone() = tz
    fun advance(d: Duration) { current += d }
}

class ServiceTest {
    private val tz = TimeZone.of("America/Bogota")
    private fun at(d: Int, h: Int, m: Int = 0) = LocalDateTime(2026, 12, d, h, m).toInstant(tz)

    private lateinit var db: AppDatabase
    private lateinit var clock: FakeClock
    private lateinit var settings: SettingsService
    private lateinit var log: ActivityLog
    private lateinit var days: DayService
    private lateinit var stats: StatsService
    private lateinit var tasks: TaskService
    private lateinit var habits: HabitService
    private lateinit var engine: Engine

    @BeforeTest fun setUp() {
        db = Room.inMemoryDatabaseBuilder<AppDatabase>()
            .setDriver(BundledSQLiteDriver())
            .setQueryCoroutineContext(Dispatchers.IO)
            .build()
        clock = FakeClock(at(10, 9), tz)
        settings = SettingsService(db)
        log = ActivityLog(db)
        days = DayService(db, clock)
        stats = StatsService(db, clock, days)
        tasks = TaskService(db, log, settings, clock)
        habits = HabitService(db, log, settings, clock)
        engine = Engine(db, log, settings, habits, days, clock)
    }

    @AfterTest fun tearDown() = db.close()

    private suspend fun today() = days.observeToday().first()
    private suspend fun logged(kind: ProgressKind) = db.progress().countKind(kind.name)
    private suspend fun task(id: Long) = assertNotNull(db.tasks().get(id))

    @Test fun completingTasksFillsTheDay() = runBlocking {
        val a = tasks.create("A", at(10, 10), Recurrence.NONE)
        val b = tasks.create("B", at(10, 11), Recurrence.NONE)
        assertEquals(DayScore(0.0, 2), today())
        assertTrue(tasks.complete(a))
        assertEquals(DayScore(1.0, 2), today())
        assertTrue(tasks.complete(b))
        assertTrue(today().isComplete)
        assertFalse(tasks.complete(b), "completing twice is a no-op")
        assertTrue(tasks.undo(b))
        assertEquals(DayScore(1.0, 2), today())
    }

    /** Regression: with separate open/done flows a task being completed was briefly in both, crashing the list. */
    @Test fun completingNeverShowsATaskTwiceNorABrokenDay() = runBlocking {
        val ids = List(12) { tasks.create("T$it", at(10, 10), Recurrence.NONE) }
        val lists = mutableListOf<List<Long>>()
        val totals = mutableSetOf<Int>()
        val jobs = listOf(
            launch(Dispatchers.Default) { tasks.observeToday().collect { l -> lists += l.map { it.task.id } } },
            launch(Dispatchers.Default) { days.observeToday().collect { totals += it.total } },
        )
        while (lists.isEmpty() || totals.isEmpty()) delay(5)
        for (id in ids) { tasks.complete(id); delay(15) }
        jobs.forEach { it.cancelAndJoin() }
        assertTrue(lists.all { it.size == ids.size && it.distinct().size == ids.size })
        assertEquals(setOf(12), totals)
    }

    @Test fun undatedTasksOnlyCountOnceDone() = runBlocking {
        val id = tasks.create("Algún día", null, Recurrence.NONE)
        tasks.create("Mañana", at(11, 9), Recurrence.NONE)
        assertEquals(DayScore.EMPTY, today())
        tasks.complete(id)
        assertEquals(DayScore(1.0, 1), today())
    }

    @Test fun givingUpATaskCountsAsNotDone() = runBlocking {
        val id = tasks.create("A", at(10, 10), Recurrence.NONE)
        tasks.fail(id)
        assertEquals(DayScore(0.0, 1), today())
    }

    @Test fun habitsCountTowardsTheDay() = runBlocking {
        habits.setWaterGoal(4)
        habits.upsertSession(HabitType.EXERCISE, "Gym", "18:00", 20)
        habits.upsertSession(HabitType.READING, "Temprano", "07:00", 30) // its time already passed: counts from tomorrow
        assertEquals(DayScore(0.0, 2), today())
        repeat(3) { habits.drink() }
        assertEquals(DayScore(0.75, 2), today())
        val gym = db.habits().sessions().single { it.name == "Gym" }
        habits.finishSession(gym.id)
        assertEquals(DayScore(1.75, 2), today())
        repeat(3) { habits.drink() }
        assertEquals(DayScore(2.0, 2), today(), "water never counts more than its goal")
        habits.restoreSession(gym, wasCompleted = true)
        assertEquals(DayScore(1.0, 2), today())
        assertEquals(DayScore(1.0, 2), days.score(kotlinx.datetime.LocalDate(2026, 12, 10)), "live and stored scores agree")
    }

    @Test fun recurringCompletionCreatesNextAndUndoRemovesIt() = runBlocking {
        val id = tasks.create("Meditar", at(10, 7, 30), Recurrence.DAILY, tags = listOf("#Salud"))
        tasks.complete(id)
        val nextId = assertNotNull(task(id).nextOccurrenceId)
        val next = task(nextId)
        assertEquals(at(11, 7, 30).toEpochMilliseconds(), next.dueAt)
        assertEquals(listOf("salud"), db.tags().namesFor(nextId))

        assertTrue(tasks.undo(id))
        assertNull(db.tasks().get(nextId))
        assertEquals(TaskStatus.PENDING.name, task(id).status)
        assertEquals(DayScore(0.0, 1), today())
        assertTrue(tasks.complete(id))
        assertTrue(today().isComplete)
    }

    @Test fun undoExpiresAfterWindow() = runBlocking {
        val id = tasks.create("A", null, Recurrence.NONE)
        tasks.complete(id)
        clock.advance(3.minutes)
        assertFalse(tasks.undo(id))
        assertTrue(tasks.undo(id, ignoreWindow = true))
    }

    @Test fun reminderThenNagsThenOverdue() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        val id = tasks.create("Leer", at(10, 9, 30), Recurrence.NONE)
        assertTrue(engine.tick().none { it.taskId == id })

        clock.current = at(10, 9, 30)
        assertEquals(NoticeKind.TASK_REMINDER, engine.tick().single { it.taskId == id }.kind)
        assertTrue(engine.tick().none { it.taskId == id }, "no duplicate reminder")

        clock.advance(15.minutes)
        assertEquals(NoticeKind.TASK_NAG, engine.tick().single { it.taskId == id }.kind)
        clock.advance(15.minutes)
        assertEquals(NoticeKind.TASK_NAG, engine.tick().single { it.taskId == id }.kind)
        clock.advance(15.minutes)
        assertEquals(NoticeKind.TASK_OVERDUE, engine.tick().single { it.taskId == id }.kind)
        assertEquals(TaskStatus.OVERDUE.name, task(id).status)
        clock.advance(60.minutes)
        assertTrue(engine.tick().none { it.taskId == id }, "no nags after overdue")
    }

    @Test fun recurringNeverGoesOverdueAndUsesLongInterval() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        val id = tasks.create("Revisar finanzas", at(10, 9, 0), Recurrence.WEEKLY)
        engine.tick()
        clock.advance(15.minutes)
        assertTrue(engine.tick().none { it.taskId == id }, "weekly waits 60 min")
        clock.advance(45.minutes)
        assertEquals(NoticeKind.TASK_NAG, engine.tick().single { it.taskId == id }.kind)
        repeat(5) { clock.advance(60.minutes); engine.tick() }
        assertEquals(TaskStatus.PENDING.name, task(id).status)
    }

    @Test fun quietHoursDelayReminders() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        clock.current = at(10, 22, 30)
        val id = tasks.create("Tarde", at(10, 22, 45), Recurrence.NONE)
        clock.current = at(10, 23, 0)
        assertTrue(engine.tick().none { it.taskId == id }, "silent during sleep")
        clock.current = at(11, 6, 59)
        assertTrue(engine.tick().none { it.taskId == id }, "still asleep")
        clock.current = at(11, 7, 0)
        assertEquals(NoticeKind.TASK_REMINDER, engine.tick().single { it.taskId == id }.kind)
    }

    @Test fun nextWakeAtPicksEarliestDue() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        tasks.create("Pronto", at(10, 9, 40), Recurrence.NONE)
        assertEquals(at(10, 9, 40), engine.nextWakeAt())
    }

    @Test fun midnightFreezesTheDayAndRevivesTasks() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        tasks.complete(tasks.create("Hecha", at(10, 10), Recurrence.NONE))
        val missed = tasks.create("Olvidada", at(10, 20), Recurrence.NONE)
        clock.current = at(11, 0, 1)
        engine.tick()
        assertEquals(listOf(DayEntity("2026-12-10", 1.0, 2)), db.days().all())
        assertEquals(0, db.stats().get()?.streak, "50% is not enough")
        assertEquals(TaskStatus.PENDING.name, task(missed).status)
        assertNull(task(missed).remindedAt)
        assertEquals(DayScore(0.0, 1), today(), "the missed task is part of the new day")
    }

    @Test fun taskFinishedAfterMidnightDoesNotFixYesterday() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        val id = tasks.create("Tarde", at(10, 20), Recurrence.NONE)
        clock.current = at(11, 0, 1)
        tasks.complete(id) // before the reset ran
        engine.tick()
        assertEquals(listOf(DayEntity("2026-12-10", 0.0, 1)), db.days().all())
        assertEquals(DayScore(1.0, 1), today())
    }

    @Test fun streakGrowsOnFulfilledDaysAndSurvivesEmptyOnes() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        for (day in 0 until 3) {
            tasks.complete(tasks.create("Día $day", null, Recurrence.NONE))
            assertEquals(day + 1, stats.observeSummary().first().streak, "today counts as soon as it is fulfilled")
            clock.current = at(11 + day, 0, 5)
            engine.tick()
            clock.current = at(11 + day, 9)
        }
        assertEquals(3, db.stats().get()?.streak)
        // Day 13: nothing planned. Day 14: a missed task.
        tasks.create("Falla", at(14, 10), Recurrence.NONE)
        clock.current = at(14, 0, 5)
        engine.tick()
        assertEquals(3, db.stats().get()?.streak)
        clock.current = at(15, 0, 5)
        engine.tick()
        assertEquals(0, db.stats().get()?.streak)
        assertEquals(3, db.stats().get()?.bestStreak)
    }

    @Test fun daysWithThePhoneOffAreClosedToo() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        tasks.complete(tasks.create("Meditar", at(10, 10), Recurrence.DAILY))
        clock.current = at(13, 9)
        engine.tick()
        assertEquals(
            listOf(DayEntity("2026-12-10", 1.0, 1), DayEntity("2026-12-11", 0.0, 1), DayEntity("2026-12-12", 0.0, 1)),
            db.days().all(),
        )
        assertEquals(0, db.stats().get()?.streak)
        assertEquals(1, db.stats().get()?.bestStreak)
    }

    @Test fun historyIsRebuiltOnceFromTheOldLog() = runBlocking {
        suspend fun old(kind: ProgressKind, points: Int, at: Instant) =
            db.progress().insert(ProgressEntity(kind = kind.name, points = points, createdAt = at.toEpochMilliseconds()))
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        db.stats().upsert(StatsEntity(points = 40, lifetimeXp = 90, streak = 4, bestStreak = 6))
        old(ProgressKind.TASK, 10, at(8, 10))
        old(ProgressKind.TASK, 10, at(8, 11))
        old(ProgressKind.UNDO, -10, at(8, 12))
        old(ProgressKind.PENALTY, -5, at(9, 0, 0)) // midnight after the 8th
        old(ProgressKind.TASK, 10, at(9, 15))
        old(ProgressKind.TASK, 10, at(10, 8)) // today: still open
        engine.tick()
        val rebuilt = listOf(DayEntity("2026-12-08", 1.0, 2), DayEntity("2026-12-09", 1.0, 1))
        assertEquals(rebuilt, db.days().all())
        assertEquals(4, db.stats().get()?.streak, "streak and record are kept")
        assertEquals(6, db.stats().get()?.bestStreak)
        old(ProgressKind.TASK, 10, at(7, 10))
        engine.tick()
        assertEquals(rebuilt, db.days().all(), "runs only once")
    }

    @Test fun summaryComparesWithThePreviousWeek() = runBlocking {
        for (d in 1..9) db.days().upsert(DayEntity("2026-12-0$d", if (d <= 3) 1.0 else 2.0, 2))
        tasks.create("Pendiente", at(10, 20), Recurrence.NONE)
        val s = stats.observeSummary().first()
        assertEquals(100, s.weekPercent, "an unfinished today does not lower the average")
        assertEquals(50, s.previousWeekPercent)
        assertTrue(assertNotNull(s.constancyDelta) > 0)
        assertEquals(7, s.week.size)
        assertTrue(s.week.last().isToday)
        assertNull(s.waterDays, "habits nobody tracks are left out")
        val before = s.constancy
        tasks.complete(db.tasks().all().single().id)
        assertTrue(stats.observeSummary().first().constancy > before)
    }

    @Test fun goodNightReportsHowMuchOfTheDayGotDone() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        tasks.complete(tasks.create("A", at(10, 10), Recurrence.NONE))
        tasks.create("B", at(10, 11), Recurrence.NONE)
        clock.current = at(10, 22)
        val night = engine.tick().map { it.message }.filterIsInstance<Message.GoodNight>().single()
        assertEquals(50, night.percent)
        assertEquals(1, night.pending)
    }

    @Test fun waterGoalIsReachedOncePerDay() = runBlocking {
        habits.setWaterGoal(2)
        habits.drink()
        val second = habits.drink()
        assertTrue(second.goalReached)
        val third = habits.drink()
        assertFalse(third.goalReached)
        assertEquals(3, logged(ProgressKind.WATER))
        assertEquals(1, logged(ProgressKind.WATER_BONUS))
        clock.advance(1.days)
        assertEquals(0, habits.observeHydration().first().currentCount, "lazy reset on a new day")
    }

    @Test fun exerciseSessionRemindsAndAutoCompletes() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        habits.upsertSession(com.baiest.discipline.domain.HabitType.EXERCISE, "mañana", "09:30", 20)
        clock.current = at(10, 9, 30)
        assertEquals(NoticeKind.EXERCISE, engine.tick().single { it.sessionId != null }.kind)
        clock.advance(15.minutes)
        assertEquals(NoticeKind.EXERCISE, engine.tick().single { it.sessionId != null }.kind, "follow-up nag")
        val id = db.habits().sessions().single().id
        habits.startSession(id)
        clock.advance(20.minutes)
        assertEquals(NoticeKind.HABIT_DONE, engine.tick().single { it.sessionId != null }.kind)
        assertEquals(1, logged(ProgressKind.EXERCISE))
        clock.advance(60.minutes)
        assertTrue(engine.tick().none { it.sessionId != null }, "done for today")
    }

    @Test fun pausedSessionWaitsAndResumesWhereItWas() = runBlocking {
        habits.upsertSession(HabitType.EXERCISE, "gym", "07:00", 20)
        val id = db.habits().sessions().single().id
        habits.startSession(id)
        clock.advance(5.minutes)
        habits.pauseSession(id)
        clock.advance(60.minutes)
        habits.pauseSession(id) // a second tap must not move the pause
        assertTrue(engine.tick().none { it.sessionId != null }, "does not finish while paused")
        assertEquals(5.minutes.inWholeMilliseconds, db.habits().session(id)!!.elapsedMs(clock.now().toEpochMilliseconds()))

        habits.resumeSession(id)
        assertEquals(clock.now() + 15.minutes, engine.nextWakeAt())
        clock.advance(14.minutes)
        assertTrue(engine.tick().none { it.sessionId != null })
        clock.advance(1.minutes)
        assertEquals(NoticeKind.HABIT_DONE, engine.tick().single { it.sessionId != null }.kind)
        assertEquals(1, logged(ProgressKind.EXERCISE))
    }

    @Test fun pausedSessionCanBeFinishedOrRestarted() = runBlocking {
        habits.upsertSession(HabitType.EXERCISE, "gym", "07:00", 20)
        val id = db.habits().sessions().single().id
        habits.startSession(id)
        habits.pauseSession(id)
        habits.finishSession(id)
        assertEquals(1, logged(ProgressKind.EXERCISE))
        habits.resumeSession(id)
        assertNull(db.habits().session(id)!!.startedAt, "nothing left to resume")
        habits.startSession(id)
        assertNull(db.habits().session(id)!!.pausedAt)
    }

    @Test fun sessionForgottenOnPauseRemindsTheNextDay() = runBlocking {
        habits.upsertSession(HabitType.EXERCISE, "gym", "10:00", 20)
        val id = db.habits().sessions().single().id
        habits.startSession(id)
        clock.advance(5.minutes)
        habits.pauseSession(id)
        clock.current = at(11, 9, 55)
        engine.tick()
        assertNotNull(db.habits().session(id)!!.pausedAt, "can still be resumed before its time")
        assertEquals(at(11, 10), engine.nextWakeAt())
        clock.current = at(11, 10)
        assertEquals(NoticeKind.EXERCISE, engine.tick().single { it.sessionId != null }.kind)
        assertNull(db.habits().session(id)!!.startedAt)
    }

    @Test fun undoDrinkTakesBackGlassAndGoal() = runBlocking {
        habits.setWaterGoal(2)
        habits.drink()
        habits.drink()
        assertEquals(1, logged(ProgressKind.WATER_BONUS))
        assertEquals(1, habits.undoDrink())
        assertEquals(1, logged(ProgressKind.WATER))
        assertEquals(0, logged(ProgressKind.WATER_BONUS))
        assertTrue(habits.drink().goalReached, "the goal can be reached again")
        assertEquals(1, habits.undoDrink())
        assertEquals(0, habits.undoDrink())
        assertEquals(0, habits.undoDrink(), "nothing left to undo")
        assertEquals(0, logged(ProgressKind.WATER))
    }

    @Test fun sessionCreatedAfterItsTimeWaitsForTomorrow() = runBlocking {
        clock.current = at(10, 18, 47)
        habits.upsertSession(com.baiest.discipline.domain.HabitType.EXERCISE, "Gym", "07:00", 15)
        assertTrue(engine.tick().none { it.sessionId != null }, "07:00 already passed today")
        clock.current = at(11, 7, 0)
        assertEquals(NoticeKind.EXERCISE, engine.tick().single { it.sessionId != null }.kind)
    }

    @Test fun pomodoroFullCycle() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        engine.tick() // flush the morning greetings
        habits.startPomodoro(50) // 2 blocks
        habits.startPomodoroBlock()
        clock.advance(25.minutes)
        assertEquals(NoticeKind.POMODORO_BREAK, engine.tick().single { it.key == "pomodoro" }.kind)
        clock.advance(5.minutes)
        assertEquals(NoticeKind.POMODORO_NEXT, engine.tick().single { it.key == "pomodoro" }.kind)
        habits.startPomodoroBlock()
        clock.advance(25.minutes)
        assertEquals(NoticeKind.POMODORO_DONE, engine.tick().single { it.key == "pomodoro" }.kind)
        assertEquals(PomodoroPhase.DONE.name, db.habits().pomodoro()?.phase)
        assertEquals(2, stats.observeSummary().first().pomodoroBlocks?.current)
    }

    @Test fun pausedPomodoroWaitsAndResumesWhereItWas() = runBlocking {
        habits.startPomodoro(50)
        habits.pausePomodoro()
        assertNull(db.habits().pomodoro()!!.pausedAt, "nothing is counting yet")
        habits.startPomodoroBlock()
        clock.advance(10.minutes)
        habits.pausePomodoro()
        clock.advance(60.minutes)
        assertTrue(engine.tick().none { it.key == "pomodoro" })

        habits.resumePomodoro()
        assertEquals(clock.now() + 15.minutes, engine.nextWakeAt())
        clock.advance(15.minutes)
        assertEquals(NoticeKind.POMODORO_BREAK, engine.tick().single { it.key == "pomodoro" }.kind)

        habits.pausePomodoro() // breaks can be paused too
        clock.advance(30.minutes)
        assertTrue(engine.tick().none { it.key == "pomodoro" })
        habits.resumePomodoro()
        clock.advance(5.minutes)
        assertEquals(NoticeKind.POMODORO_NEXT, engine.tick().single { it.key == "pomodoro" }.kind)
    }

    @Test fun dailyJobsRunOncePerDay() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        clock.current = at(10, 8, 0)
        val first = engine.tick().map { it.kind }
        assertTrue(NoticeKind.DAILY_SUMMARY in first)
        assertTrue(NoticeKind.GOOD_MORNING in first) // 07:00 + 3h window
        assertTrue(engine.tick().none { it.kind == NoticeKind.DAILY_SUMMARY })
    }
}
