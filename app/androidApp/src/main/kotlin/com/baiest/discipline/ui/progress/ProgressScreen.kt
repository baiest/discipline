package com.baiest.discipline.ui.progress

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringArrayResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.R
import com.baiest.discipline.service.Achievement
import com.baiest.discipline.service.DayProgress
import com.baiest.discipline.service.Metric
import com.baiest.discipline.service.ProgressSummary
import com.baiest.discipline.service.StatsService
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.ui.components.EmojiBadge
import com.baiest.discipline.ui.components.ListRow
import com.baiest.discipline.ui.components.Pill
import com.baiest.discipline.ui.components.QuestCard
import com.baiest.discipline.ui.components.XpBar
import com.baiest.discipline.ui.currentDate
import com.baiest.discipline.ui.theme.Quest
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.stateIn
import org.koin.androidx.compose.koinViewModel
import org.koin.compose.koinInject

@OptIn(ExperimentalCoroutinesApi::class)
class ProgressViewModel(stats: StatsService) : ViewModel() {
    val summary: StateFlow<ProgressSummary?> = currentDate().flatMapLatest { stats.observeSummary() }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), null)
}

@Composable
fun ProgressScreen(vm: ProgressViewModel = koinViewModel()) {
    val s by vm.summary.collectAsStateWithLifecycle()
    val summary = s ?: return
    LazyColumn(
        contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 40.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        item { ConstancyCard(summary) }
        item { WeekCard(summary) }
        item { StreakCard(summary) }
        item { Text(stringResource(R.string.versus_title), style = MaterialTheme.typography.headlineMedium) }
        item { VersusCard(summary) }
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(stringResource(R.string.achievements), style = MaterialTheme.typography.headlineMedium, modifier = Modifier.weight(1f))
                Text(
                    stringResource(R.string.achievements_count, summary.achievements.count { it.unlocked }, summary.achievements.size),
                    color = Quest.TextMuted, style = MaterialTheme.typography.labelLarge,
                )
            }
        }
        val rows = summary.achievements.chunked(2)
        items(rows.size) { row ->
            val pair = rows[row]
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                pair.forEach { AchievementTile(it, Modifier.weight(1f)) }
                if (pair.size == 1) Spacer(Modifier.weight(1f))
            }
        }
    }
}

@Composable
private fun ConstancyCard(s: ProgressSummary) {
    QuestCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(stringResource(R.string.constancy), color = Quest.XpLight, style = MaterialTheme.typography.labelLarge, modifier = Modifier.weight(1f))
            s.constancyDelta?.let { delta ->
                val (text, color) = when {
                    delta > 0 -> stringResource(R.string.constancy_up, delta) to Quest.Success
                    delta < 0 -> stringResource(R.string.constancy_down, -delta) to Quest.Rescue
                    else -> stringResource(R.string.constancy_same) to Quest.TextMuted
                }
                Pill(text, color, color.copy(alpha = 0.15f))
            }
        }
        Spacer(Modifier.height(8.dp))
        Text(stringResource(R.string.percent, s.constancy), style = MaterialTheme.typography.headlineLarge, fontSize = 60.sp, lineHeight = 66.sp)
        Spacer(Modifier.height(10.dp))
        XpBar(s.constancy / 100f)
        Spacer(Modifier.height(12.dp))
        Text(stringResource(R.string.constancy_hint), color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
    }
}

@Composable
private fun StreakCard(s: ProgressSummary) {
    QuestCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(stringResource(R.string.active_streak), color = Quest.Streak, style = MaterialTheme.typography.labelLarge, modifier = Modifier.weight(1f))
            if (s.streak > 0) Pill(stringResource(R.string.streak_cheer), Quest.TextMuted, Quest.SurfaceHigh)
        }
        Spacer(Modifier.height(12.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            EmojiBadge("🔥", Quest.Streak, 60.dp)
            Spacer(Modifier.width(16.dp))
            Column {
                Text(
                    stringResource(R.string.streak_record, pluralStringResource(R.plurals.days_count, s.streak, s.streak), s.bestStreak),
                    style = MaterialTheme.typography.titleLarge,
                )
                Text(stringResource(R.string.streak_hint), color = Quest.TextMuted)
            }
        }
    }
}

@Composable
private fun WeekCard(s: ProgressSummary) {
    // From resources (Monday first) so they follow the app's language, not the device's.
    val initials = stringArrayResource(R.array.weekday_initials)
    QuestCard {
        Text(stringResource(R.string.week_title), style = MaterialTheme.typography.titleLarge)
        Text(stringResource(R.string.week_subtitle), color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
        Spacer(Modifier.height(16.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            s.week.forEach { DayCell(it, initials[it.date.dayOfWeek.ordinal], Modifier.weight(1f)) }
        }
        s.weekPercent?.let {
            Spacer(Modifier.height(20.dp))
            WeekBar(stringResource(R.string.week_current), it, Quest.Success)
        }
        s.previousWeekPercent?.let {
            Spacer(Modifier.height(12.dp))
            WeekBar(stringResource(R.string.week_previous), it, Quest.Outline)
        }
    }
}

/** One day: solid green when fulfilled, a tint of it when partly done, empty when nothing was planned. */
@Composable
private fun DayCell(d: DayProgress, initial: String, modifier: Modifier) {
    val shape = RoundedCornerShape(12.dp)
    val planned = d.score.total > 0
    val background = when {
        !planned -> Quest.SurfaceHigh
        d.score.isFulfilled -> Quest.Success
        else -> Quest.Success.copy(alpha = 0.12f + 0.3f * d.score.fraction.toFloat())
    }
    Column(modifier, horizontalAlignment = Alignment.CenterHorizontally) {
        Box(
            Modifier.fillMaxWidth().aspectRatio(0.85f).clip(shape).background(background)
                .then(if (d.isToday) Modifier.border(2.dp, Quest.XpLight, shape) else Modifier),
            contentAlignment = Alignment.Center,
        ) {
            Text(
                if (planned) "${d.score.percent}" else "–",
                color = when { !planned -> Quest.TextMuted; d.score.isFulfilled -> Quest.Night; else -> Quest.Text },
                style = MaterialTheme.typography.labelLarge, maxLines = 1, softWrap = false,
            )
        }
        Spacer(Modifier.height(6.dp))
        Text(initial, color = if (d.isToday) Quest.XpLight else Quest.TextMuted, style = MaterialTheme.typography.labelLarge)
    }
}

@Composable
private fun WeekBar(label: String, percent: Int, color: Color) {
    Row {
        Text(label, modifier = Modifier.weight(1f))
        Text(stringResource(R.string.percent, percent), style = MaterialTheme.typography.labelLarge)
    }
    Spacer(Modifier.height(6.dp))
    Box(Modifier.fillMaxWidth().height(10.dp).clip(CircleShape).background(Quest.SurfaceHigh)) {
        Box(Modifier.fillMaxWidth(percent / 100f).height(10.dp).clip(CircleShape).background(color))
    }
}

/** Each thing the user tracks: these 7 days against the 7 before. */
@Composable
private fun VersusCard(s: ProgressSummary) {
    QuestCard {
        MetricRow("✅", Quest.Success, stringResource(R.string.metric_tasks), s.tasks, "${s.tasks.current}")
        s.waterDays?.let { MetricRow("💧", Quest.Water, stringResource(R.string.habit_water), it, stringResource(R.string.days_of_week, it.current)) }
        s.exerciseDays?.let { MetricRow("🏋️", Quest.Exercise, stringResource(R.string.habit_exercise), it, stringResource(R.string.days_of_week, it.current)) }
        s.readingDays?.let { MetricRow("📖", Quest.Reading, stringResource(R.string.habit_reading), it, stringResource(R.string.days_of_week, it.current)) }
        s.pomodoroBlocks?.let { MetricRow("🍅", Quest.Pomodoro, stringResource(R.string.stat_pomodoro), it, "${it.current}") }
    }
}

@Composable
private fun MetricRow(emoji: String, tint: Color, label: String, m: Metric, value: String) {
    ListRow(emoji, tint, label, stringResource(R.string.metric_before, m.previous)) {
        Text(value, style = MaterialTheme.typography.titleLarge)
        val (arrow, color) = when {
            m.current > m.previous -> "▲" to Quest.Success
            m.current < m.previous -> "▼" to Quest.Rescue
            else -> "=" to Quest.TextMuted
        }
        Text(arrow, color = color, style = MaterialTheme.typography.labelLarge)
    }
}

@Composable
private fun AchievementTile(a: Achievement, modifier: Modifier, strings: Strings = koinInject()) {
    QuestCard(
        modifier.alpha(if (a.unlocked) 1f else 0.5f),
        border = if (a.unlocked) Quest.Streak.copy(alpha = 0.6f) else null,
    ) {
        Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
            Box(
                Modifier.size(64.dp).clip(RoundedCornerShape(18.dp)).background(if (a.unlocked) Quest.Streak else Quest.SurfaceHigh),
                contentAlignment = Alignment.Center,
            ) { Text(if (a.unlocked) a.emoji else "🔒", fontSize = 30.sp) }
        }
        Spacer(Modifier.height(12.dp))
        Text(strings.achievement(a.id), style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth())
        Text(
            stringResource(if (a.unlocked) R.string.unlocked else R.string.locked),
            color = if (a.unlocked) Quest.Streak else Quest.TextMuted, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth(),
        )
    }
}
