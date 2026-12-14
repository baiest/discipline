package com.baiest.discipline.ui.habits

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.HydrationEntity
import com.baiest.discipline.data.PomodoroEntity
import com.baiest.discipline.domain.HabitType
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.service.HabitService
import com.baiest.discipline.ui.currentDate
import com.baiest.discipline.ui.UiMessage
import com.baiest.discipline.ui.ticker
import com.baiest.discipline.ui.validated
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.datetime.Instant

data class HabitsState(
    val hydration: HydrationEntity = HydrationEntity(),
    val sessions: List<HabitSessionEntity> = emptyList(),
    val pomodoro: PomodoroEntity? = null,
    val now: Instant = Instant.DISTANT_PAST,
)

@OptIn(ExperimentalCoroutinesApi::class)
class HabitsViewModel(private val habits: HabitService, private val strings: Strings) : ViewModel() {

    val state: StateFlow<HabitsState> = currentDate().flatMapLatest {
        combine(habits.observeHydration(), habits.observeSessions(), habits.observePomodoro(), ticker(30_000)) { h, s, p, now ->
            HabitsState(h, s, p, now)
        }
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), HabitsState())

    private val _messages = MutableSharedFlow<UiMessage>(extraBufferCapacity = 4)
    val messages: SharedFlow<UiMessage> = _messages

    private fun run(block: suspend () -> Unit) = viewModelScope.launch {
        strings.validated(onError = { _messages.tryEmit(UiMessage(it)) }, block = block)
    }

    /** Every tap that changes the day gets an undo, so a misclick costs nothing. */
    private fun undoable(text: String, undo: suspend () -> Unit) = _messages.tryEmit(UiMessage(text) { viewModelScope.launch { undo() } })

    fun drink() = run {
        val r = habits.drink()
        undoable(strings.waterLogged(r.count, r.goal, r.pointsEarned, r.goalReached)) { habits.undoDrink() }
    }
    fun setWaterGoal(goal: Int) = run { habits.setWaterGoal(goal) }
    fun disableWater() = run { habits.disableWater() }

    fun saveSession(type: HabitType, name: String, time: String, minutes: Int) = run { habits.upsertSession(type, name, time, minutes) }
    fun setEnabled(id: Long, enabled: Boolean) = run { habits.setSessionEnabled(id, enabled) }
    fun delete(s: HabitSessionEntity) = run {
        habits.deleteSession(s.id)
        undoable(strings.sessionDeleted()) { habits.restoreSession(s, revokeReward = false) }
    }
    /** Starts the timer and opens the full-screen countdown (which has its own cancel, so no undo snackbar). */
    fun start(s: HabitSessionEntity, then: () -> Unit) = run { habits.startSession(s.id); then() }
    fun finish(s: HabitSessionEntity) = run {
        val pts = habits.finishSession(s.id)
        undoable(strings.sessionFinished(pts)) { habits.restoreSession(s, revokeReward = true) }
    }
    fun skip(s: HabitSessionEntity) = run {
        habits.skipSession(s.id)
        undoable(strings.sessionSkipped()) { habits.restoreSession(s, revokeReward = false) }
    }

    fun startPomodoro(minutes: Int, then: () -> Unit) = run { habits.startPomodoro(minutes); then() }
}
