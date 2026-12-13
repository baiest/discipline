package com.baiest.discipline.ui.task

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.material3.TextFieldDefaults
import androidx.compose.material3.TimePicker
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.material3.rememberTimePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.unit.dp
import com.baiest.discipline.R
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.service.SettingsService
import com.baiest.discipline.service.TaskService
import com.baiest.discipline.ui.components.ChoiceChip
import com.baiest.discipline.ui.components.SectionLabel
import com.baiest.discipline.ui.formatHm
import com.baiest.discipline.ui.theme.Quest
import com.baiest.discipline.ui.validated
import kotlinx.coroutines.launch
import kotlinx.datetime.Clock
import kotlinx.datetime.DateTimeUnit
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDate
import kotlinx.datetime.LocalDateTime
import kotlinx.datetime.TimeZone
import kotlinx.datetime.atStartOfDayIn
import kotlinx.datetime.plus
import kotlinx.datetime.toInstant
import kotlinx.datetime.toLocalDateTime
import org.koin.compose.koinInject

private val XP_OPTIONS = listOf(5, 10, 20, 50)

private enum class Day { TODAY, TOMORROW, PICKED }

/** Create ([taskId] null) or edit a mission. Matches the "Nueva misión" Stitch screen. */
@OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class)
@Composable
fun TaskSheet(
    taskId: Long?,
    snackbar: SnackbarHostState,
    onDismiss: () -> Unit,
    tasks: TaskService = koinInject(),
    settings: SettingsService = koinInject(),
    strings: Strings = koinInject(),
) {
    val tz = remember { TimeZone.currentSystemDefault() }
    val today = remember { Clock.System.now().toLocalDateTime(tz).date }
    val scope = rememberCoroutineScope()
    val sheet = rememberModalBottomSheetState(skipPartiallyExpanded = true)

    var title by rememberSaveable { mutableStateOf("") }
    var points by rememberSaveable { mutableStateOf(10) }
    var hasTime by rememberSaveable { mutableStateOf(false) }
    var hour by rememberSaveable { mutableStateOf(9) }
    var minute by rememberSaveable { mutableStateOf(0) }
    var day by rememberSaveable { mutableStateOf(Day.TODAY) }
    var pickedDate by rememberSaveable { mutableStateOf(today.toString()) }
    var recurrence by rememberSaveable { mutableStateOf(Recurrence.NONE) }
    val selectedTags = remember { mutableStateListOf<String>() }
    var newTag by rememberSaveable { mutableStateOf("") }
    var addingTag by rememberSaveable { mutableStateOf(false) }
    var showTime by remember { mutableStateOf(false) }
    var showDate by remember { mutableStateOf(false) }
    var loaded by remember { mutableStateOf(taskId == null) }
    val knownTags by tasks.observeTags().collectAsState(initial = emptyList())

    LaunchedEffect(taskId) {
        if (taskId == null) {
            // Sensible default: next round hour today.
            val now = Clock.System.now().toLocalDateTime(tz)
            hour = (now.hour + 1).coerceAtMost(23)
            return@LaunchedEffect
        }
        val t = tasks.get(taskId) ?: return@LaunchedEffect onDismiss()
        title = t.title
        points = t.points
        recurrence = Recurrence.valueOf(t.recurrence)
        t.dueAt?.let { Instant.fromEpochMilliseconds(it).toLocalDateTime(tz) }?.let { due ->
            hasTime = true; hour = due.hour; minute = due.minute
            day = when (due.date) { today -> Day.TODAY; today.plus(1, DateTimeUnit.DAY) -> Day.TOMORROW; else -> Day.PICKED }
            pickedDate = due.date.toString()
        }
        selectedTags.clear(); selectedTags.addAll(tasks.tagsFor(taskId))
        loaded = true
    }

    fun targetDate(): LocalDate = when (day) {
        Day.TODAY -> today
        Day.TOMORROW -> today.plus(1, DateTimeUnit.DAY)
        Day.PICKED -> LocalDate.parse(pickedDate)
    }

    fun save() = scope.launch {
        val s = settings.get()
        val date = targetDate()
        // Without a time: one-off tasks today have no due time; recurring or future tasks use the morning reminder time.
        val due: Instant? = when {
            hasTime -> LocalDateTime(date.year, date.month, date.dayOfMonth, hour, minute).toInstant(tz)
            recurrence.isRecurring || date != today ->
                LocalDateTime(date.year, date.month, date.dayOfMonth, s.reminderHour, s.reminderMinute).toInstant(tz)
            else -> null
        }
        val tags = selectedTags.toList() + listOfNotNull(newTag.trim().takeIf { it.isNotEmpty() })
        strings.validated(onError = { msg -> scope.launch { snackbar.showSnackbar(msg) } }) {
            if (taskId == null) tasks.create(title, points, due, recurrence, tags)
            else tasks.update(taskId, title, points, due, recurrence, tags)
            sheet.hide()
            onDismiss()
        }
    }

    ModalBottomSheet(onDismissRequest = onDismiss, sheetState = sheet, containerColor = Quest.Surface, contentColor = Quest.Text) {
        if (!loaded) return@ModalBottomSheet
        Column(
            Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).imePadding().navigationBarsPadding(),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    stringResource(if (taskId == null) R.string.new_mission else R.string.edit_mission),
                    style = MaterialTheme.typography.headlineMedium, modifier = Modifier.weight(1f),
                )
                if (taskId != null) {
                    IconButton(onClick = {
                        scope.launch { tasks.delete(taskId); sheet.hide(); onDismiss() }
                    }) { Icon(Icons.Filled.Delete, stringResource(R.string.delete), tint = Quest.Rescue) }
                }
                IconButton(onClick = onDismiss) { Icon(Icons.Filled.Close, stringResource(R.string.close)) }
            }

            TextField(
                value = title, onValueChange = { title = it },
                placeholder = { Text(stringResource(R.string.mission_placeholder)) },
                singleLine = true,
                textStyle = MaterialTheme.typography.titleLarge,
                shape = RoundedCornerShape(20.dp),
                colors = TextFieldDefaults.colors(
                    focusedContainerColor = Quest.SurfaceHigh, unfocusedContainerColor = Quest.SurfaceHigh,
                    focusedIndicatorColor = Color.Transparent, unfocusedIndicatorColor = Color.Transparent,
                ),
                modifier = Modifier.fillMaxWidth(),
            )

            SectionLabel(stringResource(R.string.label_xp_reward))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                (XP_OPTIONS + listOfNotNull(points.takeIf { it !in XP_OPTIONS })).forEach { xp ->
                    ChoiceChip(stringResource(R.string.xp_reward, xp), points == xp, Modifier.weight(1f)) { points = xp }
                }
            }

            SectionLabel(stringResource(R.string.label_time_date))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                ChoiceChip(if (hasTime) "⏰ ${formatHm(hour, minute)}" else stringResource(R.string.no_time), hasTime) { showTime = true }
                if (hasTime) ChoiceChip(stringResource(R.string.clear_time), false) { hasTime = false }
                ChoiceChip(stringResource(R.string.day_today), day == Day.TODAY) { day = Day.TODAY }
                ChoiceChip(stringResource(R.string.day_tomorrow), day == Day.TOMORROW) { day = Day.TOMORROW }
                ChoiceChip(
                    if (day == Day.PICKED) LocalDate.parse(pickedDate).let { "${it.dayOfMonth}/${it.monthNumber}" } else stringResource(R.string.day_pick),
                    day == Day.PICKED,
                ) { showDate = true }
            }

            SectionLabel(stringResource(R.string.label_frequency))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Recurrence.entries.forEach { r -> ChoiceChip(strings.recurrence(r), recurrence == r) { recurrence = r } }
            }

            SectionLabel(stringResource(R.string.label_tags))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                (knownTags + selectedTags).distinct().forEach { tag ->
                    ChoiceChip("#$tag", tag in selectedTags) { if (tag in selectedTags) selectedTags.remove(tag) else selectedTags.add(tag) }
                }
                if (addingTag) {
                    TextField(
                        value = newTag, onValueChange = { newTag = it.replace(" ", "") },
                        placeholder = { Text(stringResource(R.string.tag_placeholder)) },
                        singleLine = true,
                        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
                        keyboardActions = KeyboardActions(onDone = {
                            newTag.trim().removePrefix("#").lowercase().takeIf { it.isNotEmpty() }?.let { selectedTags.add(it) }
                            newTag = ""; addingTag = false
                        }),
                        shape = RoundedCornerShape(18.dp),
                        colors = TextFieldDefaults.colors(
                            focusedContainerColor = Quest.SurfaceHigh, unfocusedContainerColor = Quest.SurfaceHigh,
                            focusedIndicatorColor = Color.Transparent, unfocusedIndicatorColor = Color.Transparent,
                        ),
                    )
                } else {
                    Box(
                        Modifier.clip(RoundedCornerShape(18.dp)).border(1.5.dp, Quest.Outline, RoundedCornerShape(18.dp))
                            .clickable { addingTag = true }.padding(horizontal = 18.dp, vertical = 14.dp),
                    ) { Text(stringResource(R.string.add_tag), color = Quest.TextMuted, style = MaterialTheme.typography.labelLarge) }
                }
            }

            Spacer(Modifier.height(8.dp))
            Button(
                onClick = { save() },
                enabled = title.isNotBlank(),
                colors = ButtonDefaults.buttonColors(containerColor = Quest.Xp),
                shape = RoundedCornerShape(20.dp),
                modifier = Modifier.fillMaxWidth().height(60.dp),
            ) {
                Text(stringResource(if (taskId == null) R.string.create_mission else R.string.save_mission), style = MaterialTheme.typography.titleMedium)
            }
            Spacer(Modifier.height(16.dp))
        }
    }

    if (showTime) {
        val state = rememberTimePickerState(hour, minute, is24Hour = true)
        AlertDialog(
            onDismissRequest = { showTime = false },
            confirmButton = { TextButton({ hour = state.hour; minute = state.minute; hasTime = true; showTime = false }) { Text(stringResource(R.string.ok)) } },
            dismissButton = { TextButton({ showTime = false }) { Text(stringResource(R.string.cancel)) } },
            text = { TimePicker(state) },
            containerColor = Quest.Surface,
        )
    }

    if (showDate) {
        // DatePicker works in UTC millis; convert the local date both ways at UTC midnight.
        val initial = LocalDate.parse(pickedDate).atStartOfDayIn(TimeZone.UTC).toEpochMilliseconds()
        val state = rememberDatePickerState(initialSelectedDateMillis = initial)
        DatePickerDialog(
            onDismissRequest = { showDate = false },
            confirmButton = {
                TextButton({
                    state.selectedDateMillis?.let {
                        pickedDate = Instant.fromEpochMilliseconds(it).toLocalDateTime(TimeZone.UTC).date.toString()
                        day = Day.PICKED
                    }
                    showDate = false
                }) { Text(stringResource(R.string.ok)) }
            },
            dismissButton = { TextButton({ showDate = false }) { Text(stringResource(R.string.cancel)) } },
        ) { DatePicker(state) }
    }
}
