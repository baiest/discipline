package com.baiest.discipline.ui.progress

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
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
import com.baiest.discipline.service.DayXp
import com.baiest.discipline.service.ProgressSummary
import com.baiest.discipline.service.StatsService
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.ui.components.EmojiBadge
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
        item { RankCard(summary) }
        item { StreakCard(summary) }
        item { WeekCard(summary.week, summary.todayXp) }
        item { Text(stringResource(R.string.stats), style = MaterialTheme.typography.headlineMedium) }
        item {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    StatTile("✅", Quest.Success, summary.tasksDoneWeek, stringResource(R.string.stat_tasks), Modifier.weight(1f))
                    StatTile("💧", Quest.Water, summary.glassesWeek, stringResource(R.string.stat_water), Modifier.weight(1f))
                }
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    StatTile("🏋️", Quest.Exercise, summary.exerciseWeek, stringResource(R.string.stat_exercise), Modifier.weight(1f))
                    StatTile("🍅", Quest.Pomodoro, summary.pomodoroBlocksWeek, stringResource(R.string.stat_pomodoro), Modifier.weight(1f))
                }
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    StatTile("📖", Quest.Reading, summary.readingWeek, stringResource(R.string.stat_reading), Modifier.weight(1f))
                    Spacer(Modifier.weight(1f))
                }
            }
        }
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
private fun RankCard(s: ProgressSummary) {
    val ranks = stringArrayResource(R.array.ranks)
    val rank = ranks[((s.level.level - 1) / 3).coerceIn(0, ranks.lastIndex)]
    QuestCard {
        Pill(stringResource(R.string.your_rank), Quest.XpLight, Quest.Xp.copy(alpha = 0.2f))
        Spacer(Modifier.height(12.dp))
        Text(stringResource(R.string.level_rank, s.level.level, rank), style = MaterialTheme.typography.headlineMedium)
        Spacer(Modifier.height(10.dp))
        Pill(stringResource(R.string.total_xp, s.lifetimeXp), Quest.Night, Quest.XpLight)
        Spacer(Modifier.height(14.dp))
        Row {
            Text(stringResource(R.string.next_level, s.level.level + 1), color = Quest.TextMuted, modifier = Modifier.weight(1f))
            Text(stringResource(R.string.xp_of, s.level.xpInLevel, s.level.xpForNext), color = Quest.XpLight, style = MaterialTheme.typography.labelLarge)
        }
        Spacer(Modifier.height(8.dp))
        XpBar(s.level.progress)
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
private fun WeekCard(week: List<DayXp>, todayXp: Int) {
    val max = (week.maxOfOrNull { it.xp } ?: 0).coerceAtLeast(1)
    // From resources (Monday first) so they follow the app's language, not the device's.
    val initials = stringArrayResource(R.array.weekday_initials)
    QuestCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text(stringResource(R.string.weekly_xp), style = MaterialTheme.typography.titleLarge)
                Text(stringResource(R.string.weekly_xp_subtitle), color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
            }
            Pill(stringResource(R.string.today_xp, todayXp), Quest.XpLight, Quest.SurfaceHigh)
        }
        Spacer(Modifier.height(20.dp))
        Row(Modifier.fillMaxWidth().height(180.dp), horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.Bottom) {
            week.forEach { d ->
                Column(Modifier.weight(1f).fillMaxHeight(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Bottom) {
                    if (d.isToday || d.xp == max && d.xp > 0) Text("${d.xp}", color = Quest.XpLight, style = MaterialTheme.typography.labelMedium)
                    Spacer(Modifier.height(4.dp))
                    val fraction = (d.xp.coerceAtLeast(0).toFloat() / max).coerceIn(0.06f, 1f)
                    Box(
                        Modifier.fillMaxWidth().fillMaxHeight(fraction * 0.8f).clip(RoundedCornerShape(14.dp))
                            .background(if (d.isToday) Brush.verticalGradient(listOf(Quest.XpLight, Quest.Xp)) else Brush.verticalGradient(listOf(Quest.SurfaceHigh, Quest.SurfaceHigh))),
                    )
                    Spacer(Modifier.height(8.dp))
                    Text(
                        initials[d.date.dayOfWeek.ordinal],
                        color = if (d.isToday) Quest.XpLight else Quest.TextMuted, style = MaterialTheme.typography.labelLarge,
                    )
                }
            }
        }
    }
}

@Composable
private fun StatTile(emoji: String, tint: Color, value: Int, label: String, modifier: Modifier) {
    QuestCard(modifier) {
        EmojiBadge(emoji, tint)
        Spacer(Modifier.height(14.dp))
        Text("$value", style = MaterialTheme.typography.headlineLarge)
        Text(label, color = Quest.TextMuted)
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
