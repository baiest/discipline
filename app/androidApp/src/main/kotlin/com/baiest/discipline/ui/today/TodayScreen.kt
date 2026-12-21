package com.baiest.discipline.ui.today

import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Check
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SnackbarDuration
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.SnackbarResult
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.baiest.discipline.R
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.TaskWithTags
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.domain.TaskStatus
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.ui.components.Pill
import com.baiest.discipline.ui.components.ProgressRing
import com.baiest.discipline.ui.components.QuestCard
import com.baiest.discipline.ui.components.XpBar
import com.baiest.discipline.ui.clockLabel
import com.baiest.discipline.ui.localHourMinute
import com.baiest.discipline.ui.task.TaskSheet
import com.baiest.discipline.ui.theme.Quest
import kotlinx.coroutines.launch
import kotlinx.datetime.Clock
import kotlinx.datetime.Instant
import kotlinx.datetime.TimeZone
import kotlinx.datetime.atStartOfDayIn
import kotlinx.datetime.toLocalDateTime
import org.koin.androidx.compose.koinViewModel
import org.koin.compose.koinInject

@Composable
fun TodayScreen(
    snackbar: SnackbarHostState,
    onOpenHabits: () -> Unit,
    onOpenAllTasks: () -> Unit,
    onOpenSession: (Long) -> Unit,
    onOpenPomodoro: () -> Unit,
    vm: TodayViewModel = koinViewModel(),
    strings: Strings = koinInject(),
) {
    val state by vm.state.collectAsStateWithLifecycle()
    val haptics = LocalHapticFeedback.current
    val context = LocalContext.current
    var editing by rememberSaveable { mutableStateOf<Long?>(null) }
    var creating by rememberSaveable { mutableStateOf(false) }
    var burst by remember { mutableStateOf<TodayEvent.Completed?>(null) }

    LaunchedEffect(Unit) {
        vm.events.collect { e ->
            when (e) {
                is TodayEvent.Completed -> {
                    haptics.performHapticFeedback(HapticFeedbackType.LongPress)
                    burst = e
                    launch {
                        val msg = if (e.chest) context.getString(R.string.snack_completed_chest, e.points, strings.celebration())
                        else context.getString(R.string.snack_completed, e.points, strings.celebration())
                        val r = snackbar.showSnackbar(msg, context.getString(R.string.action_undo), duration = SnackbarDuration.Short)
                        if (r == SnackbarResult.ActionPerformed) vm.undo(e.taskId)
                    }
                }
                is TodayEvent.Drank -> {
                    haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                    val msg = when {
                        e.goalReached -> context.getString(R.string.feedback_water_goal, e.count, e.goal, e.points)
                        e.goal > 0 -> context.getString(R.string.feedback_water_progress, e.count, e.goal, e.points)
                        else -> context.getString(R.string.feedback_water_count, e.count, e.points)
                    }
                    launch {
                        val r = snackbar.showSnackbar(msg, context.getString(R.string.action_undo), duration = SnackbarDuration.Short)
                        if (r == SnackbarResult.ActionPerformed) vm.undoDrink()
                    }
                }
            }
        }
    }

    Box(Modifier.fillMaxSize()) {
        LazyColumn(
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 120.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            item { Greeting(state) }
            item { DailyMissionCard(state) }
            if (state.hasQuickHabits) item { QuickHabits(state, onDrink = vm::drink, onOpenHabits = onOpenHabits, onOpenSession = onOpenSession, onOpenPomodoro = onOpenPomodoro) }
            item {
                Row(Modifier.fillMaxWidth().padding(top = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(stringResource(R.string.today_tasks), style = MaterialTheme.typography.headlineMedium, modifier = Modifier.weight(1f))
                    TextButton(onClick = onOpenAllTasks) { Text(stringResource(R.string.see_all_tasks), style = MaterialTheme.typography.titleMedium) }
                }
            }
            if (state.loaded && state.tasks.isEmpty()) {
                item { EmptyTasks(onCreate = { creating = true }) }
            }
            items(state.tasks, key = { it.task.id }) { item ->
                TaskRow(item, onToggle = { vm.toggle(item) }, onOpen = { editing = item.task.id })
            }
        }

        FloatingActionButton(
            onClick = { creating = true },
            containerColor = Quest.Xp,
            contentColor = Color.White,
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier.align(Alignment.BottomEnd).padding(20.dp).size(64.dp),
        ) { Icon(Icons.Filled.Add, contentDescription = stringResource(R.string.new_mission), modifier = Modifier.size(32.dp)) }

        XpBurst(burst, onDone = { burst = null }, modifier = Modifier.align(Alignment.Center))
    }

    if (creating) TaskSheet(taskId = null, snackbar = snackbar, onDismiss = { creating = false })
    editing?.let { id -> TaskSheet(taskId = id, snackbar = snackbar, onDismiss = { editing = null }) }
}

@Composable
private fun Greeting(state: TodayState) {
    val hour = remember { Clock.System.now().toLocalDateTime(TimeZone.currentSystemDefault()).hour }
    val greeting = stringResource(
        when (hour) { in 5..11 -> R.string.greeting_morning; in 12..18 -> R.string.greeting_afternoon; else -> R.string.greeting_evening },
        state.settings.name.ifBlank { stringResource(R.string.default_player_name) },
    )
    // Plain header: level lives in Progreso and the streak in the top bar.
    Column(Modifier.padding(horizontal = 4.dp)) {
        Text(greeting, style = MaterialTheme.typography.headlineMedium)
        Text(stringResource(R.string.greeting_kicker), color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
    }
}

@Composable
private fun DailyMissionCard(state: TodayState) {
    QuestCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Row(
                    Modifier.clip(CircleShape).background(Quest.SurfaceHigh).padding(horizontal = 12.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Box(Modifier.size(8.dp).clip(CircleShape).background(Quest.Success))
                    Spacer(Modifier.width(8.dp))
                    Text(stringResource(R.string.daily_mission), style = MaterialTheme.typography.labelLarge)
                }
                val headline = when {
                    state.total == 0 -> stringResource(R.string.daily_empty)
                    state.remaining == 0 -> stringResource(R.string.daily_complete)
                    state.done == 0 -> pluralStringResource(R.plurals.daily_start, state.total, state.total)
                    else -> pluralStringResource(R.plurals.daily_progress, state.remaining, state.remaining)
                }
                Text(headline, style = MaterialTheme.typography.titleLarge)
            }
            Spacer(Modifier.width(12.dp))
            ProgressRing(state.progress, Quest.Success) {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text("${(state.progress * 100).toInt()}%", style = MaterialTheme.typography.headlineMedium)
                    Text(stringResource(R.string.tasks_ratio, state.done, state.total), color = Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
                }
            }
        }
    }
}

@Composable
private fun QuickHabits(
    state: TodayState,
    onDrink: () -> Unit,
    onOpenHabits: () -> Unit,
    onOpenSession: (Long) -> Unit,
    onOpenPomodoro: () -> Unit,
) {
    // Exercise/reading open the timer of the session to do now; with nothing left today, the Habits tab.
    val openType = { type: HabitType -> sessionToOpen(state.sessions, type)?.let { onOpenSession(it.id) } ?: onOpenHabits() }
    Column {
        Row(Modifier.fillMaxWidth().padding(vertical = 4.dp)) {
            Text(stringResource(R.string.quick_habits), style = MaterialTheme.typography.titleMedium, color = Quest.TextMuted, modifier = Modifier.weight(1f))
            Text(stringResource(R.string.quick_habits_hint), style = MaterialTheme.typography.bodyMedium, color = Quest.XpLight)
        }
        Spacer(Modifier.height(8.dp))
        val water = state.hydration
        val waterLabel = if (water.dailyGoal > 0) stringResource(R.string.quick_water_goal, water.currentCount, water.dailyGoal)
        else stringResource(R.string.quick_water, water.currentCount)
        // Only habits the user has set up; tapping water logs a glass (with undo), the rest open Hábitos.
        LazyRow(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            if (state.hydration.dailyGoal > 0) item {
                HabitChip("💧", waterLabel, Quest.Water, onClick = onDrink, progress = state.hydration.currentCount.toFloat() / state.hydration.dailyGoal)
            }
            if (state.sessions.any { it.type == HabitType.EXERCISE.name }) {
                item { HabitChip("🏃", stringResource(R.string.habit_exercise), Quest.Exercise, progress = doneTodayFraction(state.sessions, HabitType.EXERCISE)) { openType(HabitType.EXERCISE) } }
            }
            if (state.sessions.any { it.type == HabitType.READING.name }) {
                item { HabitChip("📖", stringResource(R.string.habit_reading), Quest.Reading, progress = doneTodayFraction(state.sessions, HabitType.READING)) { openType(HabitType.READING) } }
            }
            if (state.pomodoroActive) item { HabitChip("🍅", stringResource(R.string.habit_pomodoro), Quest.Pomodoro, onClick = onOpenPomodoro) }
        }
    }
}

/** The running session of [type], else the earliest one not done today, else null. */
private fun sessionToOpen(sessions: List<HabitSessionEntity>, type: HabitType): HabitSessionEntity? {
    val ofType = sessions.filter { it.type == type.name }
    ofType.firstOrNull { it.startedAt != null }?.let { return it }
    val todayStart = todayStartMs()
    return ofType.filter { (it.lastCompletedAt ?: 0) < todayStart }.minByOrNull { it.time }
}

/** Share of today's [type] sessions already finished (enabled ones; all of them if none is enabled). */
private fun doneTodayFraction(sessions: List<HabitSessionEntity>, type: HabitType): Float {
    val ofType = sessions.filter { it.type == type.name }
    val todayStart = todayStartMs()
    val done = ofType.count { (it.lastCompletedAt ?: 0) >= todayStart }
    val total = ofType.count { it.enabled }.takeIf { it > 0 } ?: ofType.size
    return if (total == 0) 0f else (done.toFloat() / total).coerceAtMost(1f)
}

private fun todayStartMs(): Long {
    val tz = TimeZone.currentSystemDefault()
    return Clock.System.now().toLocalDateTime(tz).date.atStartOfDayIn(tz).toEpochMilliseconds()
}

@Composable
private fun HabitChip(emoji: String, label: String, tint: Color, progress: Float? = null, onClick: () -> Unit) {
    // The chip fills with its tint from the left as progress adds up (glasses of water, sessions
    // done today), and the emoji hops on each step.
    val fill by animateFloatAsState((progress ?: 0f).coerceIn(0f, 1f), spring(dampingRatio = 0.7f, stiffness = Spring.StiffnessLow), label = "chipFill")
    val hop = remember { Animatable(0f) }
    var lastProgress by remember { mutableStateOf(progress) }
    LaunchedEffect(progress) {
        if (progress != null && (lastProgress ?: 0f) < progress) {
            hop.snapTo(0f)
            hop.animateTo(1f, tween(520))
        }
        lastProgress = progress
    }
    Row(
        Modifier.clip(CircleShape).background(Quest.Surface)
            .drawBehind { if (fill > 0f) drawRect(tint.copy(alpha = 0.22f), size = size.copy(width = size.width * fill)) }
            .border(1.dp, tint.copy(alpha = 0.25f), CircleShape)
            .clickable(onClick = onClick).padding(horizontal = 18.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            emoji, fontSize = 20.sp,
            modifier = Modifier.graphicsLayer {
                val k = hop.value
                translationY = -10.dp.toPx() * kotlin.math.sin(k * kotlin.math.PI.toFloat()) * (1f - k * 0.3f)
                val s = 1f + 0.25f * kotlin.math.sin(k * kotlin.math.PI.toFloat())
                scaleX = s; scaleY = s
            },
        )
        Spacer(Modifier.width(8.dp))
        Text(label, style = MaterialTheme.typography.titleMedium)
    }
}

@Composable
private fun TaskRow(item: TaskWithTags, onToggle: () -> Unit, onOpen: () -> Unit) {
    val t = item.task
    val done = t.status == TaskStatus.DONE.name
    val rescue = t.status == TaskStatus.OVERDUE.name
    val bg = when { done -> Quest.SuccessBg; rescue -> Quest.RescueBg; else -> Quest.Surface }
    val accent = when { done -> Quest.Success; rescue -> Quest.Rescue; else -> Quest.XpLight }
    val time = t.dueAt?.let { Instant.fromEpochMilliseconds(it).localHourMinute() }?.let { (h, m) -> clockLabel(h, m) }

    Row(
        Modifier.fillMaxWidth().clip(MaterialTheme.shapes.large).background(bg).clickable(onClick = onOpen).padding(18.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier.size(40.dp).clip(CircleShape)
                .then(if (done) Modifier.background(Quest.Success) else Modifier.border(2.5.dp, accent.copy(alpha = 0.8f), CircleShape))
                .clickable(onClick = onToggle),
            contentAlignment = Alignment.Center,
        ) {
            if (done) Icon(Icons.Filled.Check, contentDescription = null, tint = Quest.Night)
        }
        Spacer(Modifier.width(16.dp))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            if (rescue) Pill(stringResource(R.string.rescue_mission), Quest.Rescue, Quest.Rescue.copy(alpha = 0.15f))
            Text(
                t.title, style = MaterialTheme.typography.titleMedium, maxLines = 2, overflow = TextOverflow.Ellipsis,
                textDecoration = if (done) TextDecoration.LineThrough else null,
                color = if (done) Quest.Success.copy(alpha = 0.8f) else Quest.Text,
            )
            val meta = listOfNotNull(time, item.tags.takeIf { it.isNotEmpty() }?.joinToString(" ") { "#$it" }).joinToString(" · ")
            if (meta.isNotEmpty()) Text(meta, color = if (rescue) Quest.Rescue else Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
        }
        Spacer(Modifier.width(8.dp))
        Pill(
            stringResource(if (done) R.string.xp_earned else R.string.xp_reward, t.points),
            accent, accent.copy(alpha = 0.15f),
        )
    }
}

@Composable
private fun EmptyTasks(onCreate: () -> Unit) {
    QuestCard(onClick = onCreate, border = Quest.Outline) {
        Text("🗺️", fontSize = 36.sp, modifier = Modifier.align(Alignment.CenterHorizontally))
        Spacer(Modifier.height(8.dp))
        Text(stringResource(R.string.empty_title), style = MaterialTheme.typography.titleMedium, modifier = Modifier.align(Alignment.CenterHorizontally))
        Text(stringResource(R.string.empty_subtitle), color = Quest.TextMuted, modifier = Modifier.align(Alignment.CenterHorizontally))
    }
}

/** Floating "+15 XP" that pops and rises when a mission is completed. */
@Composable
private fun XpBurst(event: TodayEvent.Completed?, onDone: () -> Unit, modifier: Modifier = Modifier) {
    val rise = remember { Animatable(0f) }
    LaunchedEffect(event) {
        if (event == null) return@LaunchedEffect
        rise.snapTo(0f)
        rise.animateTo(1f, tween(1100))
        onDone()
    }
    AnimatedVisibility(event != null, modifier, enter = scaleIn() + fadeIn(), exit = fadeOut()) {
        val e = event ?: return@AnimatedVisibility
        Column(
            Modifier.padding(bottom = (rise.value * 120).dp).alpha(1f - rise.value * 0.6f),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            if (e.chest) Text("🏆", fontSize = 64.sp)
            Text(
                stringResource(R.string.xp_reward, e.points),
                fontSize = 44.sp, fontWeight = FontWeight.Black,
                style = MaterialTheme.typography.headlineLarge.copy(
                    brush = Brush.verticalGradient(listOf(Quest.XpLight, Quest.Success)),
                ),
            )
        }
    }
}
