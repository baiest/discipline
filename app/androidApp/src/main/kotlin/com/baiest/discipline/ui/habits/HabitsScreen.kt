package com.baiest.discipline.ui.habits

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.baiest.discipline.R
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.ui.components.ChoiceChip
import com.baiest.discipline.ui.components.TimeWheel
import com.baiest.discipline.ui.components.Stepper
import com.baiest.discipline.ui.clockLabel
import com.baiest.discipline.ui.show
import androidx.compose.ui.res.pluralStringResource
import kotlinx.coroutines.launch
import com.baiest.discipline.ui.components.EmojiBadge
import com.baiest.discipline.ui.components.Pill
import com.baiest.discipline.ui.components.QuestCard
import com.baiest.discipline.ui.components.SectionLabel
import com.baiest.discipline.ui.components.WaterGlasses
import com.baiest.discipline.ui.components.XpBar
import com.baiest.discipline.ui.formatHm
import com.baiest.discipline.ui.theme.Quest
import kotlinx.datetime.TimeZone
import kotlinx.datetime.toLocalDateTime
import kotlinx.datetime.atStartOfDayIn
import org.koin.androidx.compose.koinViewModel
import org.koin.compose.koinInject

@Composable
fun HabitsScreen(
    snackbar: SnackbarHostState,
    onOpenPomodoro: () -> Unit,
    onOpenSession: (Long) -> Unit,
    vm: HabitsViewModel = koinViewModel(),
) {
    val state by vm.state.collectAsStateWithLifecycle()
    var editing by remember { mutableStateOf<HabitSessionEntity?>(null) }
    var adding by rememberSaveable { mutableStateOf(false) }
    val undoLabel = stringResource(R.string.action_undo)
    LaunchedEffect(Unit) { vm.messages.collect { m -> launch { snackbar.show(m, undoLabel) } } }

    LazyColumn(
        contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 40.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        item {
            Text(stringResource(R.string.nav_habits), style = MaterialTheme.typography.headlineLarge)
            Text(stringResource(R.string.habits_subtitle), color = Quest.TextMuted)
        }
        item { WaterCard(state, vm) }
        item { PomodoroCard(state, onOpenPomodoro, vm) }
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                SectionLabel(stringResource(R.string.sessions), Modifier.weight(1f))
                TextButton(onClick = { adding = true }) {
                    Icon(Icons.Filled.Add, null); Spacer(Modifier.width(4.dp)); Text(stringResource(R.string.add_session))
                }
            }
        }
        if (state.sessions.isEmpty()) {
            item {
                QuestCard(onClick = { adding = true }) {
                    Text(stringResource(R.string.sessions_empty), color = Quest.TextMuted)
                }
            }
        }
        items(state.sessions, key = { it.id }) { s -> SessionCard(s, state.now.toEpochMilliseconds(), vm, onEdit = { editing = s }, onOpen = { onOpenSession(s.id) }) }
    }

    if (adding) SessionDialog(null, onDismiss = { adding = false }, onSave = { t, n, time, m -> vm.saveSession(t, n, time, m); adding = false })
    editing?.let { s -> SessionDialog(s, onDismiss = { editing = null }, onSave = { t, n, time, m -> vm.saveSession(t, n, time, m); editing = null }) }
}

@Composable
private fun WaterCard(state: HabitsState, vm: HabitsViewModel) {
    val h = state.hydration
    QuestCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            EmojiBadge("💧", Quest.Water)
            Spacer(Modifier.width(14.dp))
            Column(Modifier.weight(1f)) {
                Text(stringResource(R.string.habit_water), style = MaterialTheme.typography.titleMedium)
                Text(
                    if (h.dailyGoal > 0) stringResource(R.string.water_progress, h.currentCount, h.dailyGoal)
                    else stringResource(R.string.water_no_goal, h.currentCount),
                    color = Quest.TextMuted,
                )
            }
            Pill(stringResource(R.string.xp_reward, Limits.WATER_POINTS), Quest.Water, Quest.Water.copy(alpha = 0.15f))
        }
        if (h.dailyGoal > 0) {
            Spacer(Modifier.height(16.dp))
            WaterGlasses(h.currentCount, h.dailyGoal, Quest.Water, stringResource(R.string.xp_reward, Limits.WATER_POINTS))
        }
        Spacer(Modifier.height(14.dp))
        Button(
            onClick = vm::drink, colors = ButtonDefaults.buttonColors(containerColor = Quest.Water, contentColor = Quest.Night),
            modifier = Modifier.fillMaxWidth().height(52.dp), shape = RoundedCornerShape(16.dp),
        ) { Text(stringResource(R.string.drink_glass), style = MaterialTheme.typography.titleMedium, maxLines = 1) }
        Spacer(Modifier.height(14.dp))
        // Goal stepper: a goal > 0 turns hydration reminders on; going below 1 turns them off.
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(stringResource(R.string.water_goal_label), style = MaterialTheme.typography.titleMedium, modifier = Modifier.weight(1f))
            Stepper(
                value = if (h.dailyGoal > 0) pluralStringResource(R.plurals.glasses_count, h.dailyGoal, h.dailyGoal) else stringResource(R.string.water_goal_none),
                onMinus = { if (h.dailyGoal > 1) vm.setWaterGoal(h.dailyGoal - 1) else vm.disableWater() },
                onPlus = { vm.setWaterGoal(if (h.dailyGoal == 0) 8 else (h.dailyGoal + 1).coerceAtMost(50)) },
                minusEnabled = h.dailyGoal > 0,
                plusEnabled = h.dailyGoal < 50,
                tint = Quest.Water,
            )
        }
        Text(
            stringResource(if (h.dailyGoal > 0) R.string.water_goal_hint else R.string.water_goal_off),
            color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium, modifier = Modifier.padding(top = 8.dp),
        )
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun PomodoroCard(state: HabitsState, onOpen: () -> Unit, vm: HabitsViewModel) {
    val p = state.pomodoro
    val active = p != null && p.phase != PomodoroPhase.DONE.name
    var minutes by rememberSaveable { mutableStateOf(50) }
    QuestCard(onClick = if (active) onOpen else null) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            EmojiBadge("🍅", Quest.Pomodoro)
            Spacer(Modifier.width(14.dp))
            Column(Modifier.weight(1f)) {
                Text(stringResource(R.string.habit_pomodoro), style = MaterialTheme.typography.titleMedium)
                Text(
                    if (active) stringResource(R.string.pomodoro_active, p!!.currentBlock, p.totalBlocks)
                    else stringResource(R.string.pomodoro_pitch, Limits.POMODORO_FOCUS_MINUTES, Limits.POMODORO_POINTS_PER_BLOCK),
                    color = Quest.TextMuted,
                )
            }
        }
        Spacer(Modifier.height(14.dp))
        if (active) {
            Button(onClick = onOpen, colors = ButtonDefaults.buttonColors(containerColor = Quest.Pomodoro), modifier = Modifier.fillMaxWidth().height(52.dp), shape = RoundedCornerShape(16.dp)) {
                Text(stringResource(R.string.pomodoro_continue), style = MaterialTheme.typography.titleMedium)
            }
        } else {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                listOf(25, 50, 75, 100).forEach { m ->
                    ChoiceChip(stringResource(R.string.minutes_short, m), minutes == m) { minutes = m }
                }
            }
            Spacer(Modifier.height(12.dp))
            Button(
                onClick = { vm.startPomodoro(minutes, onOpen) },
                colors = ButtonDefaults.buttonColors(containerColor = Quest.Pomodoro),
                modifier = Modifier.fillMaxWidth().height(52.dp), shape = RoundedCornerShape(16.dp),
            ) { Text(stringResource(R.string.pomodoro_start), style = MaterialTheme.typography.titleMedium) }
        }
    }
}

@Composable
private fun SessionCard(
    s: HabitSessionEntity,
    nowMs: Long,
    vm: HabitsViewModel,
    onEdit: () -> Unit,
    onOpen: () -> Unit,
    strings: Strings = koinInject(),
) {
    val type = HabitType.valueOf(s.type)
    val tint = if (type == HabitType.EXERCISE) Quest.Exercise else Quest.Reading
    val todayStart = remember(nowMs / 60_000) {
        val tz = TimeZone.currentSystemDefault()
        kotlinx.datetime.Instant.fromEpochMilliseconds(nowMs).toLocalDateTime(tz).date.atStartOfDayIn(tz).toEpochMilliseconds()
    }
    val doneToday = (s.lastCompletedAt ?: 0) >= todayStart
    val running = s.startedAt != null
    // A running session opens its countdown; otherwise the card edits the session.
    QuestCard(onClick = if (s.startedAt != null) onOpen else onEdit) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            EmojiBadge(if (type == HabitType.EXERCISE) "🏃" else "📖", tint)
            Spacer(Modifier.width(14.dp))
            Column(Modifier.weight(1f)) {
                Text("${strings.habit(type)} · ${s.name}", style = MaterialTheme.typography.titleMedium)
                Text(stringResource(R.string.session_meta, clockLabel(s.time), s.durationMinutes), color = Quest.TextMuted)
            }
            Switch(
                checked = s.enabled, onCheckedChange = { vm.setEnabled(s.id, it) },
                colors = SwitchDefaults.colors(checkedTrackColor = tint, checkedThumbColor = Quest.Night),
            )
        }
        Spacer(Modifier.height(12.dp))
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            when {
                running -> {
                    val left = ((s.startedAt!! + s.durationMinutes * 60_000L - nowMs) / 60_000L).coerceAtLeast(0)
                    Pill(stringResource(R.string.session_running, left), tint, tint.copy(alpha = 0.15f))
                    Spacer(Modifier.weight(1f))
                    Button(onClick = onOpen, colors = ButtonDefaults.buttonColors(containerColor = tint, contentColor = Quest.Night)) {
                        Text(stringResource(R.string.session_open_timer))
                    }
                }
                doneToday -> {
                    Pill(stringResource(R.string.session_done_today), Quest.Success, Quest.SuccessBg)
                    Spacer(Modifier.weight(1f))
                }
                else -> {
                    Button(onClick = onOpen, colors = ButtonDefaults.buttonColors(containerColor = tint, contentColor = Quest.Night)) {
                        Text(stringResource(R.string.action_start))
                    }
                    TextButton(onClick = { vm.skip(s) }) { Text(stringResource(R.string.action_skip_today), color = Quest.TextMuted) }
                    Spacer(Modifier.weight(1f))
                }
            }
            IconButton(onClick = { vm.delete(s) }) { Icon(Icons.Filled.Delete, stringResource(R.string.delete), tint = Quest.TextMuted) }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class, androidx.compose.material3.ExperimentalMaterial3Api::class)
@Composable
private fun SessionDialog(
    existing: HabitSessionEntity?,
    onDismiss: () -> Unit,
    onSave: (HabitType, String, String, Int) -> Unit,
    strings: Strings = koinInject(),
) {
    var type by rememberSaveable { mutableStateOf(existing?.let { HabitType.valueOf(it.type) } ?: HabitType.EXERCISE) }
    var name by rememberSaveable { mutableStateOf(existing?.name ?: "") }
    var minutes by rememberSaveable { mutableStateOf(existing?.durationMinutes ?: 30) }
    val initial = existing?.time?.split(":")?.mapNotNull { it.toIntOrNull() }
    var hour by rememberSaveable { mutableStateOf(initial?.getOrNull(0) ?: 7) }
    var minute by rememberSaveable { mutableStateOf(initial?.getOrNull(1) ?: 0) }
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Quest.Surface,
        title = { Text(stringResource(if (existing == null) R.string.add_session else R.string.edit_session)) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                if (existing == null) {
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        HabitType.entries.forEach { t -> ChoiceChip(strings.habit(t), type == t, Modifier.weight(1f)) { type = t } }
                    }
                }
                TextField(
                    value = name, onValueChange = { name = it }, singleLine = true, enabled = existing == null,
                    placeholder = { Text(stringResource(R.string.session_name_hint)) }, modifier = Modifier.fillMaxWidth(),
                )
                TimeWheel(hour, minute, { h, m -> hour = h; minute = m })
                if (type == HabitType.EXERCISE) {
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        listOf(15, 20, 30, 45, 60).forEach { m -> ChoiceChip(stringResource(R.string.minutes_short, m), minutes == m) { minutes = m } }
                    }
                } else {
                    Text(stringResource(R.string.reading_fixed, Limits.READING_DURATION_MINUTES), color = Quest.TextMuted)
                }
            }
        },
        confirmButton = {
            TextButton({
                onSave(type, name, formatHm(hour, minute), if (type == HabitType.READING) Limits.READING_DURATION_MINUTES else minutes)
            }) { Text(stringResource(R.string.save)) }
        },
        dismissButton = { TextButton(onDismiss) { Text(stringResource(R.string.cancel)) } },
    )
}
