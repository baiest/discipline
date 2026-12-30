package com.baiest.discipline.ui.pomodoro

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.R
import com.baiest.discipline.data.PomodoroEntity
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.reminders.AlarmScheduler
import com.baiest.discipline.service.HabitService
import com.baiest.discipline.ui.components.Pill
import com.baiest.discipline.ui.components.ProgressRing
import com.baiest.discipline.ui.components.TimerControls
import com.baiest.discipline.ui.theme.Quest
import com.baiest.discipline.ui.ticker
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.datetime.Instant
import org.koin.androidx.compose.koinViewModel

data class PomodoroState(val session: PomodoroEntity? = null, val now: Instant = Instant.DISTANT_PAST, val loaded: Boolean = false) {
    val phase: PomodoroPhase? get() = session?.let { PomodoroPhase.valueOf(it.phase) }
    private val phaseMs: Long get() = when (phase) {
        PomodoroPhase.FOCUS -> Limits.POMODORO_FOCUS_MINUTES * 60_000L
        PomodoroPhase.BREAK -> Limits.POMODORO_BREAK_MINUTES * 60_000L
        else -> 0L
    }
    val remainingMs: Long get() = session?.let { (phaseMs - it.elapsedMs(now.toEpochMilliseconds())).coerceAtLeast(0) } ?: 0
    val paused: Boolean get() = session?.pausedAt != null
    val progress: Float get() = if (phaseMs == 0L) 0f else 1f - remainingMs.toFloat() / phaseMs
}

class PomodoroViewModel(private val habits: HabitService, private val scheduler: AlarmScheduler) : ViewModel() {
    val state: StateFlow<PomodoroState> = combine(habits.observePomodoro(), ticker()) { p, now -> PomodoroState(p, now, true) }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), PomodoroState())

    fun startBlock() = viewModelScope.launch { habits.startPomodoroBlock() }
    fun pause() = viewModelScope.launch { habits.pausePomodoro(); scheduler.reschedule() }
    fun resume() = viewModelScope.launch { habits.resumePomodoro(); scheduler.reschedule() }
    fun abandon(then: () -> Unit) = viewModelScope.launch { habits.abandonPomodoro(); then() }

    /** The alarm normally advances phases; when the countdown hits zero on screen, advance right away. */
    fun phaseElapsed() = viewModelScope.launch { scheduler.tickAndReschedule() }
}

@Composable
fun PomodoroScreen(onClose: () -> Unit, vm: PomodoroViewModel = koinViewModel()) {
    val state by vm.state.collectAsStateWithLifecycle()
    val p = state.session
    val phase = state.phase

    LaunchedEffect(state.loaded, p == null) { if (state.loaded && p == null) onClose() }
    val elapsed = (phase == PomodoroPhase.FOCUS || phase == PomodoroPhase.BREAK) && state.remainingMs == 0L
    LaunchedEffect(elapsed, p?.phase, p?.currentBlock) { if (elapsed) vm.phaseElapsed() }
    if (p == null || phase == null) return

    val ringColor = if (phase == PomodoroPhase.BREAK) Quest.Success else Quest.Pomodoro
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(24.dp, Alignment.CenterVertically),
    ) {
        val badge = when {
            state.paused -> R.string.timer_paused_badge
            phase == PomodoroPhase.FOCUS -> R.string.pomodoro_focus_on
            phase == PomodoroPhase.BREAK -> R.string.pomodoro_break_on
            phase == PomodoroPhase.WAITING -> R.string.pomodoro_ready
            else -> R.string.pomodoro_finished
        }
        Pill(stringResource(badge), ringColor, ringColor.copy(alpha = 0.15f))

        ProgressRing(if (phase == PomodoroPhase.DONE) 1f else state.progress, if (state.paused) ringColor.copy(alpha = 0.4f) else ringColor, size = 280.dp, stroke = 18.dp) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                val big = when (phase) {
                    PomodoroPhase.FOCUS, PomodoroPhase.BREAK -> {
                        val s = state.remainingMs / 1000
                        "%02d:%02d".format(s / 60, s % 60)
                    }
                    PomodoroPhase.WAITING -> "%02d:00".format(Limits.POMODORO_FOCUS_MINUTES)
                    PomodoroPhase.DONE -> "🎉"
                }
                Text(big, fontSize = 64.sp, fontWeight = FontWeight.Black, color = if (state.paused) Quest.TextMuted else Quest.Text)
                Text(
                    stringResource(
                        if (phase == PomodoroPhase.BREAK) R.string.pomodoro_block_break else R.string.pomodoro_block_focus,
                        p.currentBlock, p.totalBlocks,
                    ),
                    color = Quest.TextMuted,
                )
            }
        }

        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            (1..p.totalBlocks).forEach { b ->
                val finished = b < p.currentBlock || phase == PomodoroPhase.DONE || (b == p.currentBlock && phase == PomodoroPhase.BREAK)
                val current = b == p.currentBlock && phase != PomodoroPhase.DONE
                Box(
                    Modifier.size(52.dp).clip(RoundedCornerShape(16.dp))
                        .background(if (finished || current) Quest.Pomodoro.copy(alpha = 0.18f) else Quest.Surface)
                        .then(if (current) Modifier.border(2.dp, Quest.Pomodoro, RoundedCornerShape(16.dp)) else Modifier),
                    contentAlignment = Alignment.Center,
                ) { Text("🍅", fontSize = 24.sp, modifier = Modifier.alpha(if (finished || current) 1f else 0.3f)) }
            }
        }

        if (phase == PomodoroPhase.DONE) BigButton(stringResource(R.string.pomodoro_back), Quest.Xp) { vm.abandon(onClose) }
        else {
            val waiting = phase == PomodoroPhase.WAITING
            TimerControls(
                counting = !waiting && !state.paused,
                label = when {
                    waiting -> stringResource(R.string.pomodoro_start_block, p.currentBlock)
                    state.paused -> stringResource(R.string.timer_resume)
                    else -> stringResource(R.string.timer_pause)
                },
                tint = ringColor,
                onToggle = { if (waiting) vm.startBlock() else if (state.paused) vm.resume() else vm.pause() },
            )
            if (phase != PomodoroPhase.BREAK) {
                Text(stringResource(R.string.pomodoro_then_break, Limits.POMODORO_BREAK_MINUTES), color = Quest.TextMuted)
            }
            TextButton(onClick = { vm.abandon(onClose) }) { Text(stringResource(R.string.pomodoro_abandon), color = Quest.TextMuted, style = MaterialTheme.typography.titleMedium) }
        }
    }
}

@Composable
private fun BigButton(text: String, color: androidx.compose.ui.graphics.Color, onClick: () -> Unit) {
    Button(
        onClick = onClick, colors = ButtonDefaults.buttonColors(containerColor = color),
        shape = RoundedCornerShape(20.dp), modifier = Modifier.fillMaxWidth().height(60.dp),
    ) { Text(text, style = MaterialTheme.typography.titleMedium) }
}
