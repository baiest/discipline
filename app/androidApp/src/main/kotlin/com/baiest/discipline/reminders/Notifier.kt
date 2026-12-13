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
import com.baiest.discipline.domain.Notice
import com.baiest.discipline.domain.NoticeKind

/** Turns engine [Notice]s into Android notifications with inline actions. */
class Notifier(private val context: Context) {
    private val manager = NotificationManagerCompat.from(context)

    fun createChannels() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return
        val nm = context.getSystemService(NotificationManager::class.java)
        nm.createNotificationChannels(
            listOf(
                NotificationChannel(CH_MISSIONS, "Misiones", NotificationManager.IMPORTANCE_HIGH)
                    .apply { description = "Recordatorios y regaños de tus misiones" },
                NotificationChannel(CH_HABITS, "Hábitos", NotificationManager.IMPORTANCE_DEFAULT)
                    .apply { description = "Agua, ejercicio, lectura y pomodoro" },
                NotificationChannel(CH_DIGEST, "Resúmenes", NotificationManager.IMPORTANCE_LOW)
                    .apply { description = "Buenos días, buenas noches y reportes" },
                NotificationChannel(CH_FEEDBACK, "Recompensas", NotificationManager.IMPORTANCE_LOW)
                    .apply { description = "Confirmación de XP ganado" },
            )
        )
    }

    fun show(n: Notice) {
        val b = NotificationCompat.Builder(context, channelFor(n.kind))
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(XP_PURPLE)
            .setContentTitle(n.title)
            .setContentText(n.body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(n.body))
            .setContentIntent(openApp())
            .setAutoCancel(true)
            .setCategory(if (n.taskId != null) NotificationCompat.CATEGORY_REMINDER else NotificationCompat.CATEGORY_STATUS)
            .setPriority(priorityFor(n.kind))
        actionsFor(n).forEach { (label, action) -> b.addAction(0, label, actionIntent(action, n)) }
        post(idFor(n.key), b)
    }

    /** Short-lived confirmation that replaces the reminder ("✅ +10 XP"). */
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

    private fun actionsFor(n: Notice): List<Pair<String, String>> = when (n.kind) {
        NoticeKind.TASK_REMINDER, NoticeKind.TASK_NAG, NoticeKind.TASK_OVERDUE, NoticeKind.MORNING_NAG ->
            if (n.taskId == null) emptyList() else listOf(
                "✅ Hecho" to ActionReceiver.DONE,
                "⏰ 5 min" to ActionReceiver.SNOOZE,
                "❌ Ahora no puedo" to ActionReceiver.FAIL,
            )
        NoticeKind.HYDRATION -> listOf("💧 Tomé agua" to ActionReceiver.DRINK, "⏰ 10 min" to ActionReceiver.WATER_SNOOZE)
        NoticeKind.EXERCISE, NoticeKind.READING ->
            if (n.sessionId == null) emptyList() else listOf("▶ Empezar" to ActionReceiver.SESSION_START, "Hoy no" to ActionReceiver.SESSION_SKIP)
        NoticeKind.POMODORO_NEXT -> listOf("▶ Siguiente bloque" to ActionReceiver.POMODORO_START)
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
        private const val XP_PURPLE = 0xFF7C4DFF.toInt()
        private const val SUCCESS_GREEN = 0xFF22C55E.toInt()
        private const val FEEDBACK_TIMEOUT_MS = 4_000L

        /** Stable id per notice key so a nag replaces the previous reminder of the same task. */
        fun idFor(key: String): Int = key.hashCode()
    }
}
