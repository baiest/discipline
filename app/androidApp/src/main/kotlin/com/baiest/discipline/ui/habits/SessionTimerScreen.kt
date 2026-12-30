package com.baiest.discipline.ui.habits

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.R
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.reminders.AlarmScheduler
import com.baiest.discipline.service.HabitService
import com.baiest.discipline.ui.components.Pill
import com.baiest.discipline.ui.components.ConfettiBurst
import com.baiest.discipline.ui.components.HeartRate
import com.baiest.discipline.ui.components.ProgressRing
import com.baiest.discipline.ui.components.TurningBook
import com.baiest.discipline.ui.components.heartbeat
import com.baiest.discipline.ui.components.rememberHeartbeat
import com.baiest.discipline.ui.theme.Quest
import com.baiest.discipline.ui.ticker
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.datetime.Instant
import org.koin.compose.koinInject
import org.koin.androidx.compose.koinViewModel

data class SessionTimerState(val session: HabitSessionEntity? = null, val now: Instant = Instant.DISTANT_PAST, val loaded: Boolean = false) {
    val totalMs: Long get() = (session?.durationMinutes ?: 0) * 60_000L
    val elapsedMs: Long get() = session?.elapsedMs(now.toEpochMilliseconds())?.coerceAtMost(totalMs) ?: 0
    val remainingMs: Long get() = totalMs - elapsedMs
    val progress: Float get() = if (totalMs == 0L) 0f else elapsedMs.toFloat() / totalMs
    /** Started and not finished; true also while [paused]. */
    val running: Boolean get() = session?.startedAt != null
    val paused: Boolean get() = session?.pausedAt != null
}

class SessionTimerViewModel(private val habits: HabitService, private val scheduler: AlarmScheduler) : ViewModel() {
    private var sessionId = 0L
    private val id = kotlinx.coroutines.flow.MutableStateFlow(0L)

    val state: StateFlow<SessionTimerState> =
        combine(habits.observeSessions(), id, ticker()) { all, wanted, now -> SessionTimerState(all.firstOrNull { it.id == wanted }, now, wanted != 0L) }
            .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), SessionTimerState())

    fun bind(sessionId: Long) { this.sessionId = sessionId; id.value = sessionId }

    /** Starts the countdown (the screen opens ready, like the pomodoro's first block). */
    fun start() = viewModelScope.launch { habits.startSession(sessionId); scheduler.reschedule() }

    fun pause() = viewModelScope.launch { habits.pauseSession(sessionId); scheduler.reschedule() }
    fun resume() = viewModelScope.launch { habits.resumeSession(sessionId); scheduler.reschedule() }

    /** Ends now with the reward (same as "Terminar" on the card). */
    fun finishNow() = viewModelScope.launch { habits.finishSession(sessionId); scheduler.reschedule() }

    /** Stops the timer without completing it: the session goes back to "not started" for today. */
    fun cancel(session: HabitSessionEntity, then: () -> Unit) = viewModelScope.launch {
        habits.restoreSession(session.copy(startedAt = null, pausedAt = null), wasCompleted = false)
        scheduler.reschedule()
        then()
    }

    /**
     * The alarm normally completes the session; when the countdown reaches zero on screen, complete it
     * right away. The tick shows the notification and speaks "session done" (the alarm path does the
     * same when the phone is locked; whichever runs first does it, the other finds nothing left).
     */
    fun elapsed() = viewModelScope.launch { scheduler.tickAndReschedule(speak = true) }
}

/**
 * Full-screen countdown for an exercise/reading session. Like the pomodoro it opens *ready* (full
 * duration, "Empezar" button) and only counts down once started; then it shows the time left, how long it
 * has been going, and buttons to pause, finish early or cancel. Keeps the screen on unless paused. Leaving
 * the screen does not stop a running session: the alarm still completes it and announces it.
 */
@Composable
fun SessionTimerScreen(
    sessionId: Long,
    onClose: () -> Unit,
    vm: SessionTimerViewModel = koinViewModel(),
    strings: Strings = koinInject(),
) {
    LaunchedEffect(sessionId) { vm.bind(sessionId) }
    val state by vm.state.collectAsStateWithLifecycle()
    val s = state.session

    val view = LocalView.current
    DisposableEffect(state.paused) {
        view.keepScreenOn = !state.paused
        onDispose { view.keepScreenOn = false }
    }

    // Remember that we saw it running, so the end of the session shows a celebration instead of closing.
    var sawRunning by remember { mutableStateOf(false) }
    if (state.running) sawRunning = true
    LaunchedEffect(state.loaded, s == null) { if (state.loaded && s == null) onClose() }
    val reachedZero = state.running && state.remainingMs == 0L
    LaunchedEffect(reachedZero) { if (reachedZero) vm.elapsed() }
    if (s == null) return

    val type = HabitType.valueOf(s.type)
    val tint = if (type == HabitType.EXERCISE) Quest.Exercise else Quest.Reading
    val done = !state.running && sawRunning
    val ready = !state.running && !sawRunning

    Column(
        Modifier.fillMaxSize().systemBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(20.dp),
    ) {
        Pill(
            stringResource(
                when {
                    done -> R.string.timer_done_badge
                    ready -> R.string.timer_ready_badge
                    state.paused -> R.string.timer_paused_badge
                    else -> R.string.timer_running_badge
                },
            ),
            if (done) Quest.Success else tint,
            (if (done) Quest.Success else tint).copy(alpha = 0.15f),
        )
        Text(
            "${if (type == HabitType.EXERCISE) "🏃" else "📖"} ${strings.habit(type)} · ${s.name}",
            style = MaterialTheme.typography.headlineMedium, textAlign = TextAlign.Center,
        )

        // Finished: confetti bursts out of the ring; exercise gets a beating heart and heart-rate line
        // (the whole ring pulses with it), reading an open book turning its pages.
        val beat by rememberHeartbeat()
        Box(contentAlignment = Alignment.Center) {
            ProgressRing(
                if (done) 1f else state.progress, if (done) Quest.Success else tint, size = 290.dp, stroke = 20.dp,
                modifier = Modifier.graphicsLayer {
                    val s = if (done && type == HabitType.EXERCISE) 1f + 0.035f * heartbeat(beat) else 1f
                    scaleX = s; scaleY = s
                },
            ) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                if (done) {
                    if (type == HabitType.EXERCISE) HeartRate(tint, Modifier.size(width = 190.dp, height = 150.dp))
                    else TurningBook(tint, Quest.Surface, Modifier.size(width = 190.dp, height = 150.dp))
                } else {
                    val sec = (state.remainingMs + 999) / 1000
                    Text("%02d:%02d".format(sec / 60, sec % 60), fontSize = 68.sp, fontWeight = FontWeight.Black)
                    Text(stringResource(if (ready) R.string.timer_minutes else R.string.timer_left), color = Quest.TextMuted)
                }
            }
            }
            if (done) ConfettiBurst(listOf(tint, Quest.Success, Quest.Xp, Quest.Streak), Modifier.size(360.dp))
        }

        if (ready) {
            Text(stringResource(R.string.timer_ready_hint), color = Quest.TextMuted, textAlign = TextAlign.Center)
            Spacer(Modifier.height(8.dp))
            BigButton(stringResource(R.string.timer_start), tint) { vm.start() }
            TextButton(onClick = onClose) { Text(stringResource(R.string.timer_back), style = MaterialTheme.typography.titleMedium) }
        } else if (done) {
            Text(stringResource(R.string.timer_done_title), style = MaterialTheme.typography.headlineSmall)
            Spacer(Modifier.height(8.dp))
            BigButton(stringResource(R.string.timer_back), Quest.Xp, onClose)
        } else {
            val elapsedMin = (state.elapsedMs / 60_000).toInt()
            Text(stringResource(R.string.timer_elapsed, elapsedMin, s.durationMinutes), style = MaterialTheme.typography.titleMedium)
            Text(stringResource(if (state.paused) R.string.timer_paused_hint else R.string.timer_hint), color = Quest.TextMuted, textAlign = TextAlign.Center)
            Spacer(Modifier.height(8.dp))
            if (state.paused) BigButton(stringResource(R.string.timer_resume), tint) { vm.resume() }
            else BigButton(stringResource(R.string.timer_pause), tint) { vm.pause() }
            OutlinedButton(
                onClick = { vm.finishNow() },
                shape = RoundedCornerShape(20.dp), border = BorderStroke(2.dp, tint),
                colors = ButtonDefaults.outlinedButtonColors(contentColor = tint),
                modifier = Modifier.fillMaxWidth().height(60.dp),
            ) { Text(stringResource(R.string.timer_finish_now), style = MaterialTheme.typography.titleMedium) }
            TextButton(onClick = onClose) { Text(stringResource(if (state.paused) R.string.timer_back else R.string.timer_minimize), style = MaterialTheme.typography.titleMedium) }
            TextButton(onClick = { vm.cancel(s, onClose) }) {
                Text(stringResource(R.string.timer_cancel), color = Quest.TextMuted, style = MaterialTheme.typography.titleMedium)
            }
        }
    }
}

@Composable
private fun BigButton(text: String, color: Color, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        colors = ButtonDefaults.buttonColors(containerColor = color, contentColor = Quest.Night),
        shape = RoundedCornerShape(20.dp),
        modifier = Modifier.fillMaxWidth().height(60.dp),
    ) { Text(text, style = MaterialTheme.typography.titleMedium) }
}
