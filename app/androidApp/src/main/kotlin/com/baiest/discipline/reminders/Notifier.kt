package com.baiest.discipline.reminders

import android.Manifest
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import com.baiest.discipline.MainActivity
import com.baiest.discipline.R
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.domain.Limits
import com.baiest.discipline.domain.Notice
import com.baiest.discipline.domain.NoticeKind

/** Turns engine [Notice]s into Android notifications with inline actions. */
class Notifier(private val context: Context, private val strings: Strings) {
    private val manager = NotificationManagerCompat.from(context)

    fun createChannels() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return
        val nm = context.getSystemService(NotificationManager::class.java)
        nm.createNotificationChannels(
            listOf(
                channel(CH_MISSIONS, R.string.channel_missions, R.string.channel_missions_desc, NotificationManager.IMPORTANCE_HIGH),
                channel(CH_HABITS, R.string.channel_habits, R.string.channel_habits_desc, NotificationManager.IMPORTANCE_DEFAULT),
                channel(CH_DIGEST, R.string.channel_digest, R.string.channel_digest_desc, NotificationManager.IMPORTANCE_LOW),
                channel(CH_FEEDBACK, R.string.channel_feedback, R.string.channel_feedback_desc, NotificationManager.IMPORTANCE_LOW),
            )
        )
    }

    /** Called on every app start too, so channel names follow a language change. */
    private fun channel(id: String, name: Int, desc: Int, importance: Int) =
        NotificationChannel(id, context.getString(name), importance).apply { description = context.getString(desc) }

    fun show(n: Notice) {
        val title = strings.title(n.message)
        val body = strings.body(n.message)
        val b = NotificationCompat.Builder(context, channelFor(n.kind))
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(XP_PURPLE)
            .setContentTitle(title)
            .setContentText(body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(body))
            .setContentIntent(openApp())
            .setAutoCancel(true)
            .setCategory(if (n.taskId != null) NotificationCompat.CATEGORY_REMINDER else NotificationCompat.CATEGORY_STATUS)
            .setPriority(priorityFor(n.kind))
        actionsFor(n).forEach { (label, action) -> b.addAction(0, label, actionIntent(action, n)) }
        post(idFor(n.key), b)
    }

    /** Silent notification shown while [SpeechService] reads a reminder aloud. */
    fun speaking(): android.app.Notification =
        NotificationCompat.Builder(context, CH_FEEDBACK)
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(XP_PURPLE)
            .setContentTitle(context.getString(R.string.speech_notification))
            .setContentIntent(openApp())
            .setSilent(true)
            .setPriority(NotificationCompat.PRIORITY_LOW)
            .build()

    /** Short-lived confirmation that replaces the reminder ("✅ ¡Misión cumplida!"). */
    fun feedback(key: String, title: String, body: String) {
        val b = NotificationCompat.Builder(context, CH_FEEDBACK)
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(SUCCESS_GREEN)
            .setContentTitle(title)
            .setContentText(body)
            .setContentIntent(openApp())
            .setAutoCancel(true)
            .setOnlyAlertOnce(true)
            .setTimeoutAfter(FEEDBACK_TIMEOUT_MS)
        post(idFor(key), b)
    }

    fun cancel(key: String) = manager.cancel(idFor(key))

    private fun post(id: Int, b: NotificationCompat.Builder) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
            ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED
        ) return
        manager.notify(id, b.build())
    }

    private fun label(id: Int, vararg args: Any) = context.getString(id, *args)

    private fun actionsFor(n: Notice): List<Pair<String, String>> = when (n.kind) {
        NoticeKind.TASK_REMINDER, NoticeKind.TASK_NAG, NoticeKind.TASK_OVERDUE, NoticeKind.MORNING_NAG ->
            if (n.taskId == null) emptyList() else listOf(
                label(R.string.action_done) to ActionReceiver.DONE,
                label(R.string.action_snooze_minutes, Limits.SNOOZE_MINUTES) to ActionReceiver.SNOOZE,
                label(R.string.action_fail) to ActionReceiver.FAIL,
            )
        NoticeKind.HYDRATION -> listOf(
            label(R.string.action_drink) to ActionReceiver.DRINK,
            label(R.string.action_snooze_minutes, Limits.WATER_SNOOZE_MINUTES) to ActionReceiver.WATER_SNOOZE,
        )
        NoticeKind.EXERCISE, NoticeKind.READING ->
            if (n.sessionId == null) emptyList() else listOf(
                label(R.string.action_start) to ActionReceiver.SESSION_START,
                label(R.string.action_skip_today) to ActionReceiver.SESSION_SKIP,
            )
        NoticeKind.POMODORO_NEXT -> listOf(label(R.string.action_next_block) to ActionReceiver.POMODORO_START)
        else -> emptyList()
    }

    private fun actionIntent(action: String, n: Notice): PendingIntent {
        val intent = Intent(context, ActionReceiver::class.java)
            .setAction(action)
            .putExtra(ActionReceiver.EXTRA_KEY, n.key)
            .putExtra(ActionReceiver.EXTRA_TASK_ID, n.taskId ?: -1L)
            .putExtra(ActionReceiver.EXTRA_SESSION_ID, n.sessionId ?: -1L)
        // Request code must differ per (notification, action) or PendingIntents overwrite each other.
        return PendingIntent.getBroadcast(
            context, (n.key + action).hashCode(), intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
    }

    private fun openApp(): PendingIntent = PendingIntent.getActivity(
        context, 0,
        Intent(context, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP),
        PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
    )

    private fun channelFor(kind: NoticeKind) = when (kind) {
        NoticeKind.TASK_REMINDER, NoticeKind.TASK_NAG, NoticeKind.TASK_OVERDUE, NoticeKind.MORNING_NAG -> CH_MISSIONS
        NoticeKind.HYDRATION, NoticeKind.EXERCISE, NoticeKind.READING, NoticeKind.HABIT_DONE,
        NoticeKind.POMODORO_BREAK, NoticeKind.POMODORO_NEXT, NoticeKind.POMODORO_DONE -> CH_HABITS
        NoticeKind.DAILY_SUMMARY, NoticeKind.GOOD_MORNING, NoticeKind.GOOD_NIGHT, NoticeKind.WEEKLY_REPORT -> CH_DIGEST
    }

    private fun priorityFor(kind: NoticeKind) = when (channelFor(kind)) {
        CH_MISSIONS -> NotificationCompat.PRIORITY_HIGH
        CH_DIGEST -> NotificationCompat.PRIORITY_LOW
        else -> NotificationCompat.PRIORITY_DEFAULT
    }

    companion object {
        const val CH_MISSIONS = "missions"
        const val CH_HABITS = "habits"
        const val CH_DIGEST = "digest"
        const val CH_FEEDBACK = "feedback"
        const val SPEAKING_ID = 0x5E7C4
        private const val XP_PURPLE = 0xFF7C4DFF.toInt()
        private const val SUCCESS_GREEN = 0xFF22C55E.toInt()
        private const val FEEDBACK_TIMEOUT_MS = 4_000L

        /** Stable id per notice key so a nag replaces the previous reminder of the same task. */
        fun idFor(key: String): Int = key.hashCode()
    }
}
