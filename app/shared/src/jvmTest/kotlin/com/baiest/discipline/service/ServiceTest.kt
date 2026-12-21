package com.baiest.discipline.service

import androidx.room.Room
import androidx.sqlite.driver.bundled.BundledSQLiteDriver
import com.baiest.discipline.data.AppDatabase
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.NoticeKind
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.domain.TaskStatus
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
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
    private lateinit var ledger: Ledger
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
        ledger = Ledger(db)
        tasks = TaskService(db, ledger, settings, clock)
        habits = HabitService(db, ledger, settings, clock)
        engine = Engine(db, ledger, settings, habits, clock)
    }

    @AfterTest fun tearDown() = db.close()

    private suspend fun points() = db.stats().get()?.points ?: 0
    private suspend fun task(id: Long) = assertNotNull(db.tasks().get(id))

    @Test fun completeAwardsPointsAndChest() = runBlocking {
        val a = tasks.create("A", 10, at(10, 10), Recurrence.NONE)
        val b = tasks.create("B", 20, at(10, 11), Recurrence.NONE)
        val r1 = assertNotNull(tasks.complete(a))
        assertFalse(r1.chestEarned)
        assertEquals(10, points())
        val r2 = assertNotNull(tasks.complete(b))
        assertTrue(r2.chestEarned)
        assertEquals(10 + 20 + Limits.DAILY_CHEST_BONUS, points())
        assertNull(tasks.complete(b), "completing twice is a no-op")
    }

    @Test fun recurringCompletionCreatesNextAndUndoRemovesIt() = runBlocking {
        val id = tasks.create("Meditar", 15, at(10, 7, 30), Recurrence.DAILY, tags = listOf("#Salud"))
        tasks.complete(id)
        val nextId = assertNotNull(task(id).nextOccurrenceId)
        val next = task(nextId)
        assertEquals(at(11, 7, 30).toEpochMilliseconds(), next.dueAt)
        assertEquals(listOf("salud"), db.tags().namesFor(nextId))

        assertTrue(tasks.undo(id))
        assertNull(db.tasks().get(nextId))
        assertEquals(TaskStatus.PENDING.name, task(id).status)
        assertEquals(0, points(), "task points and today's chest are both reverted")
        assertEquals(0, db.stats().get()?.lifetimeXp)

        // Completing again re-earns the chest.
        val again = assertNotNull(tasks.complete(id))
        assertTrue(again.chestEarned)
    }

    @Test fun undoExpiresAfterWindow() = runBlocking {
        val id = tasks.create("A", 10, null, Recurrence.NONE)
        tasks.complete(id)
        clock.advance(3.minutes)
        assertFalse(tasks.undo(id))
        assertTrue(tasks.undo(id, ignoreWindow = true))
    }

    @Test fun pointsNeverNegative() = runBlocking {
        val id = tasks.create("A", 10, at(9, 10), Recurrence.NONE) // due yesterday
        settings.setMarker(Engine.M_RESET, "2026-12-09")
        engine.tick() // midnight reset → penalty 5 on 0 points
        assertEquals(0, points())
        assertEquals(TaskStatus.PENDING.name, task(id).status, "revived as rescue mission")
    }

    @Test fun reminderThenNagsThenOverdue() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        val id = tasks.create("Leer", 10, at(10, 9, 30), Recurrence.NONE)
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
        val id = tasks.create("Revisar finanzas", 10, at(10, 9, 0), Recurrence.WEEKLY)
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
        val id = tasks.create("Tarde", 10, at(10, 22, 45), Recurrence.NONE)
        clock.current = at(10, 23, 0)
        assertTrue(engine.tick().none { it.taskId == id }, "silent during sleep")
        clock.current = at(11, 6, 59)
        assertTrue(engine.tick().none { it.taskId == id }, "still asleep")
        clock.current = at(11, 7, 0)
        assertEquals(NoticeKind.TASK_REMINDER, engine.tick().single { it.taskId == id }.kind)
    }

    @Test fun nextWakeAtPicksEarliestDue() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        tasks.create("Pronto", 10, at(10, 9, 40), Recurrence.NONE)
        assertEquals(at(10, 9, 40), engine.nextWakeAt())
    }

    @Test fun midnightResetStreakAndPenalty() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        val done = tasks.create("Hecha", 10, at(10, 10), Recurrence.NONE)
        tasks.complete(done) // +10 +50 chest (only task) = 60
        val missed = tasks.create("Olvidada", 10, at(10, 20), Recurrence.NONE)
        clock.current = at(11, 0, 1)
        engine.tick()
        // Any overdue task breaks the streak, even with completions; penalty 5.
        assertEquals(0, db.stats().get()?.streak)
        assertEquals(60 - 5, points())
        assertEquals(TaskStatus.PENDING.name, task(missed).status)
        assertNull(task(missed).remindedAt)
    }

    @Test fun streakGrowsOnCleanDays() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        for (day in 0 until 3) {
            val id = tasks.create("Día $day", 10, null, Recurrence.NONE)
            tasks.complete(id)
            clock.current = at(11 + day, 0, 5)
            engine.tick()
            clock.current = at(11 + day, 9)
        }
        assertEquals(3, db.stats().get()?.streak)
        assertEquals(3, db.stats().get()?.bestStreak)
    }

    @Test fun streakBreaksOnIdleOrSkippedDay() = runBlocking {
        settings.setMarker(Engine.M_RESET, "2026-12-10")
        tasks.complete(tasks.create("Día 1", 10, null, Recurrence.NONE))
        clock.current = at(11, 0, 5)
        engine.tick()
        assertEquals(1, db.stats().get()?.streak)
        // Day 11: nothing completed → back to 0.
        clock.current = at(12, 0, 5)
        engine.tick()
        assertEquals(0, db.stats().get()?.streak)

        tasks.complete(tasks.create("Día 12", 10, null, Recurrence.NONE))
        clock.current = at(13, 0, 5)
        engine.tick()
        assertEquals(1, db.stats().get()?.streak)
        // Day 13 completed, but the app never ticked on day 14: that empty day breaks the streak.
        clock.current = at(13, 9)
        tasks.complete(tasks.create("Día 13", 10, null, Recurrence.NONE))
        clock.current = at(15, 9)
        engine.tick()
        assertEquals(0, db.stats().get()?.streak)
        assertEquals(1, db.stats().get()?.bestStreak)
    }

    @Test fun hydrationBonusPaidOnce() = runBlocking {
        habits.setWaterGoal(2)
        habits.drink()
        val second = habits.drink()
        assertTrue(second.goalReached)
        val third = habits.drink()
        assertFalse(third.goalReached)
        assertEquals(3 * Limits.WATER_POINTS + Limits.WATER_GOAL_BONUS, points())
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
        assertEquals(Limits.EXERCISE_POINTS, points())
        clock.advance(60.minutes)
        assertTrue(engine.tick().none { it.sessionId != null }, "done for today")
    }

    @Test fun undoDrinkTakesBackGlassAndBonus() = runBlocking {
        habits.setWaterGoal(2)
        habits.drink()
        habits.drink()
        assertEquals(2 * Limits.WATER_POINTS + Limits.WATER_GOAL_BONUS, points())
        assertEquals(1, habits.undoDrink())
        assertEquals(Limits.WATER_POINTS, points(), "glass and bonus revoked")
        assertEquals(Limits.WATER_POINTS + Limits.WATER_GOAL_BONUS, habits.drink().pointsEarned, "bonus can be earned again")
        assertEquals(1, habits.undoDrink())
        assertEquals(0, habits.undoDrink())
        assertEquals(0, habits.undoDrink(), "nothing left to undo")
        assertEquals(0, points())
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
        assertEquals(2 * Limits.POMODORO_POINTS_PER_BLOCK, points())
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
