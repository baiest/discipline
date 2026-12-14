package com.baiest.discipline.ui.today

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.data.HabitSessionEntity
import com.baiest.discipline.data.HydrationEntity
import com.baiest.discipline.domain.PomodoroPhase
import com.baiest.discipline.data.TaskWithTags
import com.baiest.discipline.domain.Settings
import com.baiest.discipline.domain.TaskStatus
import com.baiest.discipline.service.HabitService
import com.baiest.discipline.service.ProgressSummary
import com.baiest.discipline.service.SettingsService
import com.baiest.discipline.service.StatsService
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
    val done: Int = 0,
    val total: Int = 0,
    val summary: ProgressSummary? = null,
    val hydration: HydrationEntity = HydrationEntity(),
    val sessions: List<HabitSessionEntity> = emptyList(),
    val pomodoroActive: Boolean = false,
    val settings: Settings = Settings(),
    val loaded: Boolean = false,
) {
    val progress: Float get() = if (total == 0) 0f else done.toFloat() / total
    val remaining: Int get() = total - done
    val hasQuickHabits: Boolean get() = hydration.dailyGoal > 0 || sessions.isNotEmpty() || pomodoroActive
}

/** One-shot UI events. */
sealed interface TodayEvent {
    data class Completed(val taskId: Long, val points: Int, val chest: Boolean) : TodayEvent
    data class Drank(val count: Int, val goal: Int, val points: Int, val goalReached: Boolean) : TodayEvent
}

@OptIn(ExperimentalCoroutinesApi::class)
class TodayViewModel(
    private val tasks: TaskService,
    private val habits: HabitService,
    stats: StatsService,
    settings: SettingsService,
) : ViewModel() {

    val state: StateFlow<TodayState> = currentDate().flatMapLatest {
        val habitsNow = combine(habits.observeHydration(), habits.observeSessions(), habits.observePomodoro()) { w, s, p -> Triple(w, s, p) }
        combine(tasks.observeToday(), stats.observeSummary(), habitsNow, settings.settings) { today, summary, (water, sessions, pomodoro), s ->
            // One list ordered by time, as in the design: done, rescue and pending missions interleave.
            val all = (today.open + today.doneToday).sortedWith(
                compareBy<TaskWithTags> { it.task.dueAt == null }.thenBy { it.task.dueAt }.thenBy { it.task.id },
            )
            TodayState(
                all, today.doneToday.size, today.total, summary, water,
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
        } else {
            tasks.complete(item.task.id)?.let { _events.emit(TodayEvent.Completed(item.task.id, it.pointsEarned, it.chestEarned)) }
        }
    }

    fun undo(taskId: Long) = viewModelScope.launch { tasks.undo(taskId) }

    fun undoDrink() = viewModelScope.launch { habits.undoDrink() }

    fun drink() = viewModelScope.launch {
        val r = habits.drink()
        _events.emit(TodayEvent.Drank(r.count, r.goal, r.pointsEarned, r.goalReached))
    }
}
