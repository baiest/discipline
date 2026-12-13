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

    private val _messages = MutableSharedFlow<String>(extraBufferCapacity = 4)
    val messages: SharedFlow<String> = _messages

    private fun run(block: suspend () -> Unit) = viewModelScope.launch {
        strings.validated(onError = { _messages.tryEmit(it) }, block = block)
    }

    fun drink() = run { habits.drink() }
    fun setWaterGoal(goal: Int) = run { habits.setWaterGoal(goal) }
    fun disableWater() = run { habits.disableWater() }

    fun saveSession(type: HabitType, name: String, time: String, minutes: Int) = run { habits.upsertSession(type, name, time, minutes) }
    fun setEnabled(id: Long, enabled: Boolean) = run { habits.setSessionEnabled(id, enabled) }
    fun delete(id: Long) = run { habits.deleteSession(id) }
    fun start(id: Long) = run { habits.startSession(id) }
    fun finish(id: Long) = run { habits.finishSession(id) }
    fun skip(id: Long) = run { habits.skipSession(id) }

    fun startPomodoro(minutes: Int, then: () -> Unit) = run { habits.startPomodoro(minutes); then() }
}
