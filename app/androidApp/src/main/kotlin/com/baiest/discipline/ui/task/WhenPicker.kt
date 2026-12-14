package com.baiest.discipline.ui.task

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringArrayResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.baiest.discipline.R
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.ui.clockLabel
import com.baiest.discipline.ui.components.ChoiceChip
import com.baiest.discipline.ui.components.SectionLabel
import com.baiest.discipline.ui.theme.Quest
import kotlinx.datetime.DateTimeUnit
import kotlinx.datetime.DayOfWeek
import kotlinx.datetime.LocalDate
import kotlinx.datetime.plus

/** "vie 18 dic", from resources so it follows the app language. */
@Composable
fun shortDate(date: LocalDate): String {
    val days = stringArrayResource(R.array.weekday_short)
    val months = stringArrayResource(R.array.month_short)
    return stringResource(R.string.short_date, days[date.dayOfWeek.ordinal], date.dayOfMonth, months[date.monthNumber - 1])
}

/** Next date on or after [from] that falls on [day]. */
fun nextWeekday(from: LocalDate, day: DayOfWeek): LocalDate {
    var d = from
    while (d.dayOfWeek != day) d = d.plus(1, DateTimeUnit.DAY)
    return d
}

/** Next date on or after [from] whose day of month is [dayOfMonth] (skips months that are too short). */
fun nextMonthDay(from: LocalDate, dayOfMonth: Int): LocalDate {
    var d = from
    repeat(400) {
        if (d.dayOfMonth == dayOfMonth) return d
        d = d.plus(1, DateTimeUnit.DAY)
    }
    return from
}

/**
 * The "¿Cuándo? / ¿Se repite?" part of the mission sheet.
 *
 * A summary card states in one sentence when the mission happens and when it repeats; below it the
 * user picks the day and time, then the frequency. For weekly and monthly missions a week strip or
 * a month grid shows the chosen day, and tapping another day moves the mission there.
 *
 * [effectiveDate] is the date that will actually be saved: it differs from [date] when today's time
 * already passed and the mission moves to its next occurrence ([movedToTomorrow]).
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun WhenPicker(
    today: LocalDate,
    date: LocalDate,
    effectiveDate: LocalDate,
    movedToTomorrow: Boolean,
    firesAt: Pair<Int, Int>?,
    hasTime: Boolean,
    hour: Int,
    minute: Int,
    recurrence: Recurrence,
    strings: Strings,
    onDate: (LocalDate) -> Unit,
    onPickDate: () -> Unit,
    onPickTime: () -> Unit,
    onClearTime: () -> Unit,
    onRecurrence: (Recurrence) -> Unit,
) {
    val tomorrow = today.plus(1, DateTimeUnit.DAY)
    val weekdayNames = stringArrayResource(R.array.weekday_names)

    SectionLabel(stringResource(R.string.label_when))
    // Summary: "Mañana · 7:00 a. m." + "Cada martes · próxima: mar 15 dic".
    Column(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).background(Quest.SurfaceHigh)
            .border(1.dp, Quest.Xp.copy(alpha = 0.35f), RoundedCornerShape(20.dp)).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        val dayLabel = when (effectiveDate) {
            today -> stringResource(R.string.day_today)
            tomorrow -> stringResource(R.string.day_tomorrow)
            else -> shortDate(effectiveDate)
        }
        // Without its own time a recurring/future mission still fires at the morning reminder time: say so.
        val timeLabel = firesAt?.let { (h, m) -> clockLabel(h, m) } ?: stringResource(R.string.when_no_time)
        Text("📅 $dayLabel · $timeLabel", style = MaterialTheme.typography.titleMedium)
        val repeatLine = when (recurrence) {
            Recurrence.NONE -> stringResource(R.string.repeat_once)
            Recurrence.DAILY -> stringResource(R.string.repeat_daily)
            Recurrence.WEEKLY -> stringResource(R.string.repeat_weekly, weekdayNames[effectiveDate.dayOfWeek.ordinal])
            Recurrence.BIWEEKLY -> stringResource(R.string.repeat_biweekly, weekdayNames[effectiveDate.dayOfWeek.ordinal])
            Recurrence.MONTHLY -> stringResource(R.string.repeat_monthly, effectiveDate.dayOfMonth)
        }
        Text("🔁 $repeatLine", color = Quest.TextMuted)
        if (movedToTomorrow) Text(stringResource(R.string.moved_tomorrow), color = Quest.Streak, style = MaterialTheme.typography.bodyMedium)
    }

    FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        ChoiceChip(stringResource(R.string.day_today), date == today) { onDate(today) }
        ChoiceChip(stringResource(R.string.day_tomorrow), date == tomorrow) { onDate(tomorrow) }
        val picked = date != today && date != tomorrow
        ChoiceChip(if (picked) "📆 ${shortDate(date)}" else stringResource(R.string.day_pick_date), picked, onClick = onPickDate)
    }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        ChoiceChip(if (hasTime) "⏰ ${clockLabel(hour, minute)}" else stringResource(R.string.add_time), hasTime, onClick = onPickTime)
        if (hasTime) ChoiceChip(stringResource(R.string.when_no_time), false, onClick = onClearTime)
    }

    SectionLabel(stringResource(R.string.label_repeat))
    FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Recurrence.entries.forEach { r -> ChoiceChip(strings.recurrence(r), recurrence == r) { onRecurrence(r) } }
    }
    when (recurrence) {
        Recurrence.NONE -> Unit
        Recurrence.DAILY -> WeekStrip(selected = DayOfWeek.entries.toSet(), onPick = null)
        Recurrence.WEEKLY, Recurrence.BIWEEKLY -> {
            WeekStrip(selected = setOf(effectiveDate.dayOfWeek), onPick = { d -> onDate(nextWeekday(today, d)) })
            Text(stringResource(R.string.repeat_tap_day), color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
        }
        Recurrence.MONTHLY -> {
            MonthGrid(selected = effectiveDate.dayOfMonth, onPick = { d -> onDate(nextMonthDay(today, d)) })
            Text(stringResource(R.string.repeat_tap_day), color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
        }
    }
}

@Composable
private fun WeekStrip(selected: Set<DayOfWeek>, onPick: ((DayOfWeek) -> Unit)?) {
    val initials = stringArrayResource(R.array.weekday_initials)
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        DayOfWeek.entries.forEach { d ->
            DayDot(initials[d.ordinal], d in selected, Modifier.weight(1f), onPick?.let { { it(d) } })
        }
    }
}

@Composable
private fun MonthGrid(selected: Int, onPick: (Int) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        (1..31).chunked(7).forEach { week ->
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                week.forEach { d -> DayDot("$d", d == selected, Modifier.weight(1f)) { onPick(d) } }
                repeat(7 - week.size) { Spacer(Modifier.weight(1f)) }
            }
        }
    }
}

@Composable
private fun DayDot(label: String, selected: Boolean, modifier: Modifier, onClick: (() -> Unit)?) {
    var m = modifier.aspectRatio(1f).clip(CircleShape)
        .background(if (selected) Quest.Xp else Quest.SurfaceHigh)
    if (onClick != null) m = m.clickable(onClick = onClick)
    Box(m, contentAlignment = Alignment.Center) {
        Text(
            label,
            color = if (selected) Color.White else Quest.TextMuted,
            fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium,
            style = MaterialTheme.typography.bodyMedium,
        )
    }
}
