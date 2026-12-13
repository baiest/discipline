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

fun Instant?.localTime(): String? = this?.toLocalDateTime(TimeZone.currentSystemDefault())?.let {
    "%02d:%02d".format(it.hour, it.minute)
}

fun formatHm(hour: Int, minute: Int) = "%02d:%02d".format(hour, minute)
