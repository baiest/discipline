package com.baiest.discipline.ui.today

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.HydrationEntity
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.data.TaskWithTags
import com.baiest.discipline.domain.DayScore
import com.baiest.discipline.domain.Settings
import com.baiest.discipline.domain.Rules
import com.baiest.discipline.domain.TaskStatus
import com.baiest.discipline.service.HabitService
import com.baiest.discipline.service.AppClock
import com.baiest.discipline.service.DayService
import com.baiest.discipline.service.SettingsService
import com.baiest.discipline.service.TaskService
import com.baiest.discipline.ui.currentDate
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch

data class TodayState(
    val tasks: List<TaskWithTags> = emptyList(),
    val day: DayScore = DayScore.EMPTY,
    val hydration: HydrationEntity = HydrationEntity(),
    val sessions: List<HabitSessionEntity> = emptyList(),
    val pomodoroActive: Boolean = false,
    val settings: Settings = Settings(),
    val loaded: Boolean = false,
) {
    val remaining: Int get() = day.total - day.completed
    val hasQuickHabits: Boolean get() = hydration.dailyGoal > 0 || sessions.isNotEmpty() || pomodoroActive
}

/** One-shot UI events. */
sealed interface TodayEvent {
    data class Completed(val taskId: Long) : TodayEvent
    data class Drank(val count: Int, val goal: Int, val goalReached: Boolean) : TodayEvent
}

@OptIn(ExperimentalCoroutinesApi::class)
class TodayViewModel(
    private val tasks: TaskService,
    private val habits: HabitService,
    days: DayService,
    private val settings: SettingsService,
    private val clock: AppClock,
) : ViewModel() {

    val state: StateFlow<TodayState> = currentDate().flatMapLatest {
        val habitsNow = combine(habits.observeHydration(), habits.observeSessions(), habits.observePomodoro()) { w, s, p -> Triple(w, s, p) }
        combine(tasks.observeToday(), days.observeToday(), habitsNow, settings.settings) { today, day, (water, sessions, pomodoro), s ->
            TodayState(
                today, day, water,
                sessions = sessions.filter { it.enabled },
                pomodoroActive = pomodoro != null && pomodoro.phase != PomodoroPhase.DONE.name,
                settings = s, loaded = true,
            )
        }
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), TodayState())

    private val _events = MutableSharedFlow<TodayEvent>(extraBufferCapacity = 4)
    val events: SharedFlow<TodayEvent> = _events

    fun toggle(item: TaskWithTags) = viewModelScope.launch {
        if (item.task.status == TaskStatus.DONE.name) {
            tasks.undo(item.task.id, ignoreWindow = true)
        } else if (tasks.complete(item.task.id)) {
            _events.emit(TodayEvent.Completed(item.task.id))
        }
    }

    /** True the first time it is called on a given day, so finishing the day is celebrated only once. */
    suspend fun claimDayCelebration(): Boolean {
        val today = Rules.localDate(clock.now(), clock.zone()).toString()
        if (settings.marker(M_CELEBRATED) == today) return false
        settings.setMarker(M_CELEBRATED, today)
        return true
    }

    fun undo(taskId: Long) = viewModelScope.launch { tasks.undo(taskId) }

    fun undoDrink() = viewModelScope.launch { habits.undoDrink() }

    fun drink() = viewModelScope.launch {
        val r = habits.drink()
        _events.emit(TodayEvent.Drank(r.count, r.goal, r.goalReached))
    }

    private companion object {
        const val M_CELEBRATED = "celebrated.day"
    }
}
