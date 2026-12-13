package com.baiest.discipline.ui.today

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.data.HydrationEntity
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
    val settings: Settings = Settings(),
    val loaded: Boolean = false,
) {
    val progress: Float get() = if (total == 0) 0f else done.toFloat() / total
    val remaining: Int get() = total - done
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
        combine(tasks.observeToday(), stats.observeSummary(), habits.observeHydration(), settings.settings) { today, summary, water, s ->
            // One list ordered by time, as in the design: done, rescue and pending missions interleave.
            val all = (today.open + today.doneToday).sortedWith(
                compareBy<TaskWithTags> { it.task.dueAt == null }.thenBy { it.task.dueAt }.thenBy { it.task.id },
            )
            TodayState(all, today.doneToday.size, today.total, summary, water, s, loaded = true)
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

    fun drink() = viewModelScope.launch {
        val r = habits.drink()
        _events.emit(TodayEvent.Drank(r.count, r.goal, r.pointsEarned, r.goalReached))
    }
}
