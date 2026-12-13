package com.baiest.discipline.reminders

import com.baiest.discipline.data.SchedulingChanges
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.launch

/**
 * While the process is alive, re-arms the alarm whenever scheduling-relevant tables change
 * (new task, edited time, habit settings…). Only [AlarmScheduler.reschedule] runs here — it is
 * read-only — so DB writes made by a tick cannot loop back into another tick.
 */
class ReminderSync(private val changes: SchedulingChanges, private val scheduler: AlarmScheduler) {

    @OptIn(FlowPreview::class)
    fun start(scope: CoroutineScope) {
        scope.launch {
            // Catch up on anything missed while the process was dead, then arm.
            scheduler.tickAndReschedule()
            changes.flow()
                .drop(1) // initial emission; already handled above
                .debounce(DEBOUNCE_MS)
                .collect { scheduler.reschedule() }
        }
    }

    private companion object {
        const val DEBOUNCE_MS = 500L
    }
}
