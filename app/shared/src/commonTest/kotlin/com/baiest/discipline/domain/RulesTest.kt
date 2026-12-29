package com.baiest.discipline.domain

import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDateTime
import kotlinx.datetime.TimeZone
import kotlinx.datetime.toInstant
import kotlinx.datetime.toLocalDateTime
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class RulesTest {
    private val tz = TimeZone.of("America/Bogota")
    private fun at(y: Int, mo: Int, d: Int, h: Int, mi: Int = 0): Instant = LocalDateTime(y, mo, d, h, mi).toInstant(tz)
    private fun Instant.local() = toLocalDateTime(tz)

    @Test fun dailyNextOccurrenceKeepsTimeOfDay() {
        val next = Rules.nextOccurrence(at(2026, 12, 10, 7, 30), Recurrence.DAILY, now = at(2026, 12, 10, 8), tz = tz)
        assertEquals(at(2026, 12, 11, 7, 30), next)
    }

    @Test fun nextOccurrenceSkipsMissedDaysUntilFuture() {
        val next = Rules.nextOccurrence(at(2026, 12, 1, 7, 30), Recurrence.DAILY, now = at(2026, 12, 10, 8), tz = tz)
        assertEquals(at(2026, 12, 11, 7, 30), next)
    }

    @Test fun weeklyBiweeklyMonthly() {
        val due = at(2026, 1, 31, 9)
        val now = at(2026, 1, 31, 10)
        assertEquals(at(2026, 2, 7, 9), Rules.nextOccurrence(due, Recurrence.WEEKLY, now, tz))
        assertEquals(at(2026, 2, 14, 9), Rules.nextOccurrence(due, Recurrence.BIWEEKLY, now, tz))
        // Calendar month: Jan 31 + 1 month clamps to Feb 28.
        assertEquals(28, Rules.nextOccurrence(due, Recurrence.MONTHLY, now, tz).local().dayOfMonth)
    }

    @Test fun nextOccurrenceWithoutDueStartsFromNow() {
        val now = at(2026, 12, 10, 15, 45)
        assertEquals(at(2026, 12, 11, 15, 45), Rules.nextOccurrence(null, Recurrence.DAILY, now, tz))
    }

    @Test fun nagLevels() {
        assertEquals(0, Rules.nagLevel(0, 3))
        assertEquals(1, Rules.nagLevel(1, 3))
        assertEquals(2, Rules.nagLevel(2, 3)) // 0.66
        assertEquals(3, Rules.nagLevel(3, 4)) // 0.75
        assertEquals(0, Rules.nagLevel(0, 4))
    }

    @Test fun sleepWindowWrapsMidnight() {
        assertTrue(Rules.inSleepWindow(at(2026, 12, 10, 23), tz, 22, 7))
        assertTrue(Rules.inSleepWindow(at(2026, 12, 10, 3), tz, 22, 7))
        assertFalse(Rules.inSleepWindow(at(2026, 12, 10, 7), tz, 22, 7))
        assertFalse(Rules.inSleepWindow(at(2026, 12, 10, 21), tz, 22, 7))
        assertTrue(Rules.inSleepWindow(at(2026, 12, 10, 14), tz, 13, 15))
    }

    @Test fun pushOutOfSleepMovesToWakeHour() {
        assertEquals(at(2026, 12, 11, 7), Rules.pushOutOfSleep(at(2026, 12, 10, 23), tz, 22, 7))
        assertEquals(at(2026, 12, 11, 7), Rules.pushOutOfSleep(at(2026, 12, 11, 2), tz, 22, 7))
        val awake = at(2026, 12, 10, 12)
        assertEquals(awake, Rules.pushOutOfSleep(awake, tz, 22, 7))
    }

    private fun day(done: Double, total: Int = 10) = DayScore(done, total)

    @Test fun dayIsFulfilledFromEightyPercent() {
        assertFalse(DayScore(7.9, 10).isFulfilled)
        assertTrue(DayScore(8.0, 10).isFulfilled)
        assertTrue(DayScore(4.0, 5).isFulfilled)
        assertFalse(DayScore.EMPTY.isFulfilled)
        assertFalse(DayScore.EMPTY.isComplete)
        assertTrue(DayScore(5.0, 5).isComplete)
        assertFalse(DayScore(4.875, 5).isComplete)
        assertEquals(4, DayScore(4.875, 5).completed)
    }

    @Test fun streak() {
        assertEquals(6, Rules.streakAfter(5, day(8.0)))
        assertEquals(0, Rules.streakAfter(5, day(7.9)))
        assertEquals(0, Rules.streakAfter(5, day(0.0)))
        assertEquals(5, Rules.streakAfter(5, DayScore.EMPTY), "a day with nothing planned is neutral")
    }

    @Test fun constancyGrowsWithFulfilledDays() {
        assertEquals(0.0, Rules.constancy(emptyList()))
        assertEquals(0.40, Rules.constancy(List(7) { day(10.0) }), 0.01)
        assertEquals(0.89, Rules.constancy(List(30) { day(10.0) }), 0.01)
        // An 80% day never lowers it, however high it already is.
        val high = List(100) { day(10.0) }
        assertTrue(Rules.constancy(high + day(8.0)) >= Rules.constancy(high))
    }

    @Test fun constancyDipsALittleOnABadDay() {
        val before = List(30) { day(10.0) }
        val after = Rules.constancy(before + day(0.0))
        assertEquals(Rules.constancy(before) * 0.93, after, 1e-9)
        assertEquals(after, Rules.constancy(before + day(0.0) + DayScore.EMPTY), "empty days are neutral")
        assertEquals(Rules.constancy(before), Rules.peakConstancy(before + day(0.0)))
    }

    @Test fun hydrationInterval() {
        assertEquals(120, Rules.hydrationIntervalMinutes(4))
        assertEquals(120, Rules.hydrationIntervalMinutes(8))
        assertEquals(96, Rules.hydrationIntervalMinutes(10))
        assertEquals(30, Rules.hydrationIntervalMinutes(50))
    }

    @Test fun pomodoroBlocks() {
        assertEquals(1, Rules.pomodoroBlocks(25))
        assertEquals(1, Rules.pomodoroBlocks(40))
        assertEquals(4, Rules.pomodoroBlocks(100))
    }

    @Test fun nagIntervalAndOverdue() {
        val s = Settings()
        assertEquals(15, Rules.nagIntervalMinutes(Recurrence.NONE, s))
        assertEquals(15, Rules.nagIntervalMinutes(Recurrence.DAILY, s))
        assertEquals(60, Rules.nagIntervalMinutes(Recurrence.WEEKLY, s))
        assertFalse(Rules.nagMakesOverdue(Recurrence.NONE, 1, 3))
        assertTrue(Rules.nagMakesOverdue(Recurrence.NONE, 2, 3))
        assertFalse(Rules.nagMakesOverdue(Recurrence.DAILY, 5, 3))
    }

    @Test fun parseHHMM() {
        assertEquals(7, Rules.parseHHMM("07:30")?.hour)
        assertEquals(null, Rules.parseHHMM("25:00"))
        assertEquals(null, Rules.parseHHMM("abc"))
    }

    @Test fun nextDailyAt() {
        assertEquals(at(2026, 12, 10, 9), Rules.nextDailyAt(at(2026, 12, 10, 8), tz, 9, 0))
        assertEquals(at(2026, 12, 11, 9), Rules.nextDailyAt(at(2026, 12, 10, 9), tz, 9, 0))
    }

    @Test fun messagesCarryTheirKind() {
        assertEquals(NoticeKind.TASK_NAG, Notice("k", Message.TaskNag(2, "", "Leer")).kind)
        assertEquals(NoticeKind.EXERCISE, Message.HabitReminder(HabitType.EXERCISE, "x", 20).kind)
        assertEquals(NoticeKind.READING, Message.HabitReminder(HabitType.READING, "x", 30).kind)
        assertTrue(Message.randomVariant() >= 0)
    }

    @Test fun validationRaisesCode() {
        val e = kotlin.runCatching { validate(false, ValidationError.EMPTY_TITLE) }.exceptionOrNull()
        assertEquals(ValidationError.EMPTY_TITLE, (e as ValidationException).error)
    }
}
