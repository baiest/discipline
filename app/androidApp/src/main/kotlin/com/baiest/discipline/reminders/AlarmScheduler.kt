package com.baiest.discipline.reminders

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import android.util.Log
import com.baiest.discipline.MainActivity
import com.baiest.discipline.service.Engine
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.domain.Message
import kotlinx.datetime.Instant

/**
 * Keeps exactly one alarm armed: at [Engine.nextWakeAt]. Every caller (alarm, boot, data change,
 * notification action) ends with [reschedule], so the alarm always reflects the current DB.
 */
class AlarmScheduler(
    private val context: Context,
    private val engine: Engine,
    private val notifier: Notifier,
    private val speaker: Speaker,
    private val strings: Strings,
) {
    private val alarms = context.getSystemService(AlarmManager::class.java)
    private val mutex = Mutex()

    /**
     * Runs the engine, shows what it produced and arms the next alarm. Safe to call anytime.
     * With [speak] (alarm-driven ticks only) the new reminders are also read aloud if voice is on.
     */
    suspend fun tickAndReschedule(speak: Boolean = false) {
        val notices = mutex.withLock {
            val produced = runCatching { engine.tick() }
                .onSuccess { notices -> notices.forEach(notifier::show) }
                .onFailure { Log.e(TAG, "tick failed", it) }
                .getOrDefault(emptyList())
            rescheduleLocked()
            produced
        }
        // Outside the lock: speech takes seconds and must not hold up other ticks.
        // "Session done" is always announced (the user asked for it); the rest only with voice reminders on.
        if (speak) {
            val lines = notices.filter { speaker.enabled || it.message is Message.HabitDone }.map { strings.spoken(it.message) }
            // Background apps are muted, so speak from a short foreground service; inline if refused.
            if (lines.isNotEmpty() && !SpeechService.start(context, lines)) speaker.say(lines, force = true)
        }
    }

    /** Re-arms the alarm without running jobs (used after plain data edits). */
    suspend fun reschedule() = mutex.withLock { rescheduleLocked() }

    private suspend fun rescheduleLocked() {
        val at = runCatching { engine.nextWakeAt() }.getOrElse {
            Log.e(TAG, "nextWakeAt failed", it); return
        }
        arm(at)
    }

    private fun arm(at: Instant) {
        val pi = PendingIntent.getBroadcast(
            context, REQUEST_CODE,
            Intent(context, AlarmReceiver::class.java).setAction(ACTION_TICK),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        val ms = at.toEpochMilliseconds()
        if (canScheduleExact()) {
            // An "alarm clock" alarm, not a plain exact one: battery savers (Oppo/ColorOS, Xiaomi, Samsung)
            // defer or drop ordinary alarms while the phone sleeps, but they let user alarms ring.
            // Side effect: the system shows the next reminder time as the "next alarm".
            val show = PendingIntent.getActivity(
                context, REQUEST_CODE, Intent(context, MainActivity::class.java),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
            )
            alarms.setAlarmClock(AlarmManager.AlarmClockInfo(ms, show), pi)
        } else {
            // Without the exact-alarm grant reminders may arrive a few minutes late, but they still arrive.
            alarms.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, ms, pi)
        }
        Log.d(TAG, "next wake at $at (exact=${canScheduleExact()})")
    }

    fun canScheduleExact(): Boolean =
        Build.VERSION.SDK_INT < Build.VERSION_CODES.S || alarms.canScheduleExactAlarms()

    companion object {
        private const val TAG = "AlarmScheduler"
        private const val REQUEST_CODE = 1
        const val ACTION_TICK = "com.baiest.discipline.TICK"
    }
}
