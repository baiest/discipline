package com.baiest.discipline.reminders

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log
import com.baiest.discipline.R
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.service.HabitService
import com.baiest.discipline.service.TaskService
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import org.koin.core.component.KoinComponent
import org.koin.core.component.inject

/** Scope for receiver work; [BroadcastReceiver.goAsync] keeps the process alive until finish(). */
private val receiverScope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

private fun BroadcastReceiver.runAsync(tag: String, block: suspend () -> Unit) {
    val pending = goAsync()
    receiverScope.launch {
        try {
            block()
        } catch (e: Exception) {
            Log.e(tag, "receiver failed", e)
        } finally {
            pending.finish()
        }
    }
}

/** Fired by the single exact alarm. */
class AlarmReceiver : BroadcastReceiver(), KoinComponent {
    private val scheduler: AlarmScheduler by inject()

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != AlarmScheduler.ACTION_TICK) return
        runAsync("AlarmReceiver") { scheduler.tickAndReschedule(speak = true) }
    }
}

/** Alarms are wiped on reboot and become wrong on clock/zone changes: re-arm. */
class SystemEventReceiver : BroadcastReceiver(), KoinComponent {
    private val scheduler: AlarmScheduler by inject()

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action !in HANDLED) return
        runAsync("SystemEventReceiver") { scheduler.tickAndReschedule() }
    }

    private companion object {
        val HANDLED = setOf(
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED,
            Intent.ACTION_TIME_CHANGED,
            Intent.ACTION_TIMEZONE_CHANGED,
            "android.app.action.SCHEDULE_EXACT_ALARM_PERMISSION_STATE_CHANGED",
        )
    }
}

/** Handles notification buttons without opening the app. */
class ActionReceiver : BroadcastReceiver(), KoinComponent {
    private val tasks: TaskService by inject()
    private val habits: HabitService by inject()
    private val scheduler: AlarmScheduler by inject()
    private val notifier: Notifier by inject()

    override fun onReceive(context: Context, intent: Intent) {
        val key = intent.getStringExtra(EXTRA_KEY) ?: return
        val taskId = intent.getLongExtra(EXTRA_TASK_ID, -1L)
        val sessionId = intent.getLongExtra(EXTRA_SESSION_ID, -1L)
        runAsync("ActionReceiver") {
            when (intent.action) {
                DONE -> {
                    val r = tasks.complete(taskId)
                    if (r == null) notifier.cancel(key)
                    else notifier.feedback(
                        key, context.getString(R.string.feedback_done_title),
                        context.getString(if (r.chestEarned) R.string.feedback_xp_chest else R.string.feedback_xp, r.pointsEarned),
                    )
                }
                SNOOZE -> {
                    tasks.snooze(taskId)
                    notifier.feedback(
                        key, context.getString(R.string.feedback_snoozed_title),
                        context.getString(R.string.feedback_snoozed_body, Limits.SNOOZE_MINUTES),
                    )
                }
                FAIL -> {
                    tasks.fail(taskId)
                    notifier.cancel(key)
                }
                DRINK -> {
                    val r = habits.drink()
                    val body = when {
                        r.goalReached -> context.getString(R.string.feedback_water_goal, r.count, r.goal, r.pointsEarned)
                        r.goal > 0 -> context.getString(R.string.feedback_water_progress, r.count, r.goal, r.pointsEarned)
                        else -> context.getString(R.string.feedback_water_count, r.count, r.pointsEarned)
                    }
                    notifier.feedback(key, context.getString(R.string.feedback_water_title), body)
                }
                WATER_SNOOZE -> {
                    habits.snoozeWater()
                    notifier.cancel(key)
                }
                SESSION_START -> {
                    habits.startSession(sessionId)
                    notifier.feedback(key, context.getString(R.string.feedback_session_title), context.getString(R.string.feedback_session_body))
                }
                SESSION_SKIP -> {
                    habits.skipSession(sessionId)
                    notifier.cancel(key)
                }
                POMODORO_START -> {
                    habits.startPomodoroBlock()
                    notifier.feedback(
                        key, context.getString(R.string.feedback_focus_title),
                        context.getString(R.string.feedback_focus_body, Limits.POMODORO_FOCUS_MINUTES),
                    )
                }
                else -> return@runAsync
            }
            scheduler.reschedule()
        }
    }

    companion object {
        const val DONE = "com.baiest.discipline.action.DONE"
        const val SNOOZE = "com.baiest.discipline.action.SNOOZE"
        const val FAIL = "com.baiest.discipline.action.FAIL"
        const val DRINK = "com.baiest.discipline.action.DRINK"
        const val WATER_SNOOZE = "com.baiest.discipline.action.WATER_SNOOZE"
        const val SESSION_START = "com.baiest.discipline.action.SESSION_START"
        const val SESSION_SKIP = "com.baiest.discipline.action.SESSION_SKIP"
        const val POMODORO_START = "com.baiest.discipline.action.POMODORO_START"
        const val EXTRA_KEY = "key"
        const val EXTRA_TASK_ID = "taskId"
        const val EXTRA_SESSION_ID = "sessionId"
    }
}
