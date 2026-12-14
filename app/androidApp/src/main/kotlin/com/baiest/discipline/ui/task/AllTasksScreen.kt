package com.baiest.discipline.ui.task

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.baiest.discipline.R
import com.baiest.discipline.data.TaskWithTags
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.domain.TaskStatus
import com.baiest.discipline.i18n.Strings
import com.baiest.discipline.service.TaskService
import com.baiest.discipline.ui.clockLabel
import com.baiest.discipline.ui.components.Pill
import com.baiest.discipline.ui.components.QuestCard
import com.baiest.discipline.ui.components.SectionLabel
import com.baiest.discipline.ui.theme.Quest
import kotlinx.datetime.Clock
import kotlinx.datetime.DateTimeUnit
import kotlinx.datetime.Instant
import kotlinx.datetime.LocalDate
import kotlinx.datetime.TimeZone
import kotlinx.datetime.plus
import kotlinx.datetime.toLocalDateTime
import org.koin.compose.koinInject

private enum class Group(val label: Int) {
    OVERDUE(R.string.group_overdue),
    TODAY(R.string.group_today),
    TOMORROW(R.string.group_tomorrow),
    WEEK(R.string.group_week),
    LATER(R.string.group_later),
    NO_DATE(R.string.group_no_date),
}

private fun groupOf(item: TaskWithTags, today: LocalDate, tz: TimeZone): Group {
    val t = item.task
    if (t.status == TaskStatus.OVERDUE.name) return Group.OVERDUE
    val due = t.dueAt?.let { Instant.fromEpochMilliseconds(it).toLocalDateTime(tz).date } ?: return Group.NO_DATE
    return when {
        due < today -> Group.OVERDUE
        due == today -> Group.TODAY
        due == today.plus(1, DateTimeUnit.DAY) -> Group.TOMORROW
        due <= today.plus(7, DateTimeUnit.DAY) -> Group.WEEK
        else -> Group.LATER
    }
}

/**
 * Every open mission, not just today's: grouped by when it is due (overdue, today, tomorrow, next 7
 * days, later, no date). Tapping one opens the same sheet used to create it, to edit or delete it.
 */
@Composable
fun AllTasksScreen(
    snackbar: SnackbarHostState,
    onClose: () -> Unit,
    tasks: TaskService = koinInject(),
    strings: Strings = koinInject(),
) {
    val all by remember { tasks.observeAllOpen() }.collectAsState(initial = null)
    var editing by remember { mutableStateOf<Long?>(null) }
    val tz = remember { TimeZone.currentSystemDefault() }
    val today = remember { Clock.System.now().toLocalDateTime(tz).date }
    val groups = remember(all) { all.orEmpty().groupBy { groupOf(it, today, tz) }.toSortedMap() }

    LazyColumn(
        contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 40.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                IconButton(onClick = onClose) { Icon(Icons.AutoMirrored.Filled.ArrowBack, stringResource(R.string.back)) }
                Text(stringResource(R.string.all_tasks_title), style = MaterialTheme.typography.headlineMedium)
            }
            Text(stringResource(R.string.all_tasks_subtitle), color = Quest.TextMuted, modifier = Modifier.padding(start = 12.dp))
        }
        if (all != null && all!!.isEmpty()) {
            item { QuestCard { Text(stringResource(R.string.all_tasks_empty), color = Quest.TextMuted) } }
        }
        groups.forEach { (group, items) ->
            item(key = "h-$group") {
                Row(Modifier.padding(top = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                    SectionLabel(stringResource(group.label), Modifier.weight(1f))
                    Text("${items.size}", color = Quest.TextMuted, style = MaterialTheme.typography.labelLarge)
                }
            }
            items(items, key = { it.task.id }) { item ->
                TaskLine(item, group, today, tz, strings) { editing = item.task.id }
            }
        }
    }

    editing?.let { id -> TaskSheet(taskId = id, snackbar = snackbar, onDismiss = { editing = null }) }
}

@Composable
private fun TaskLine(item: TaskWithTags, group: Group, today: LocalDate, tz: TimeZone, strings: Strings, onOpen: () -> Unit) {
    val t = item.task
    val overdue = group == Group.OVERDUE
    val due = t.dueAt?.let { Instant.fromEpochMilliseconds(it).toLocalDateTime(tz) }
    val dayLabel = due?.date?.let { d ->
        when (d) {
            today -> stringResource(R.string.day_today)
            today.plus(1, DateTimeUnit.DAY) -> stringResource(R.string.day_tomorrow)
            else -> shortDate(d)
        }
    }
    val recurrence = Recurrence.valueOf(t.recurrence)
    val meta = listOfNotNull(
        dayLabel?.let { "📅 $it" },
        due?.let { clockLabel(it.hour, it.minute) },
        recurrence.takeIf { it.isRecurring }?.let { "🔁 ${strings.recurrence(it)}" },
        item.tags.takeIf { it.isNotEmpty() }?.joinToString(" ") { "#$it" },
    ).joinToString(" · ")

    Row(
        Modifier.fillMaxWidth().clip(MaterialTheme.shapes.large)
            .background(if (overdue) Quest.RescueBg else Quest.Surface)
            .clickable(onClick = onOpen).padding(horizontal = 18.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(t.title, style = MaterialTheme.typography.titleMedium, maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (meta.isNotEmpty()) Text(meta, color = if (overdue) Quest.Rescue else Quest.TextMuted, style = MaterialTheme.typography.bodyMedium)
        }
        Spacer(Modifier.width(8.dp))
        val accent = if (overdue) Quest.Rescue else Quest.XpLight
        Pill(stringResource(R.string.xp_reward, t.points), accent, accent.copy(alpha = 0.15f))
    }
}
