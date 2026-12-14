package com.baiest.discipline.ui

import com.baiest.discipline.domain.ValidationException
import com.baiest.discipline.i18n.Strings
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flow
import kotlinx.datetime.Clock
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDate
import kotlinx.datetime.TimeZone
import kotlinx.datetime.toLocalDateTime

/**
 * Emits the local date now and again whenever it changes. Screens re-query with
 * `flatMapLatest` on it so "today" never goes stale after midnight while the app is open.
 */
fun currentDate(): Flow<LocalDate> = flow {
    while (true) {
        emit(Clock.System.now().toLocalDateTime(TimeZone.currentSystemDefault()).date)
        delay(30_000)
    }
}.distinctUntilChanged()

/** A snackbar message; with [undo] it gets a "Deshacer" action. */
class UiMessage(val text: String, val undo: (() -> Unit)? = null)

/** Shows [message], running its undo when the user taps the action. */
suspend fun androidx.compose.material3.SnackbarHostState.show(message: UiMessage, undoLabel: String) {
    val result = showSnackbar(
        message.text,
        actionLabel = if (message.undo != null) undoLabel else null,
        duration = androidx.compose.material3.SnackbarDuration.Short,
    )
    if (result == androidx.compose.material3.SnackbarResult.ActionPerformed) message.undo?.invoke()
}

/** Emits the current instant every [periodMs]; drives countdowns. */
fun ticker(periodMs: Long = 1_000): Flow<Instant> = flow {
    while (true) {
        emit(Clock.System.now())
        delay(periodMs)
    }
}

/** Runs [block]; a validation failure becomes a localized message for a snackbar, anything else is rethrown. */
suspend fun Strings.validated(onError: (String) -> Unit, block: suspend () -> Unit) {
    try {
        block()
    } catch (e: ValidationException) {
        onError(error(e.error))
    }
}

/** Hour and minute of [this] instant in the device zone. */
fun Instant.localHourMinute(): Pair<Int, Int> = toLocalDateTime(TimeZone.currentSystemDefault()).let { it.hour to it.minute }

/** A clock time the way the phone shows it: "19:00" or "7:00 p. m." depending on the 24-hour setting. */
fun formatClock(context: android.content.Context, hour: Int, minute: Int): String {
    val cal = java.util.Calendar.getInstance().apply {
        set(java.util.Calendar.HOUR_OF_DAY, hour)
        set(java.util.Calendar.MINUTE, minute)
    }
    return android.text.format.DateFormat.getTimeFormat(context).format(cal.time)
}

@androidx.compose.runtime.Composable
fun clockLabel(hour: Int, minute: Int): String = formatClock(androidx.compose.ui.platform.LocalContext.current, hour, minute)

/** "07:00" → "7:00 a. m." on 12-hour phones; unparseable text is returned as is. */
@androidx.compose.runtime.Composable
fun clockLabel(hhmm: String): String {
    val parts = hhmm.split(":").mapNotNull { it.toIntOrNull() }
    return if (parts.size == 2) clockLabel(parts[0], parts[1]) else hhmm
}

fun formatHm(hour: Int, minute: Int) = "%02d:%02d".format(hour, minute)
