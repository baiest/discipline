package com.baiest.discipline.ui.settings

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.PowerManager
import android.provider.Settings as AndroidSettings
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.runtime.rememberCoroutineScope
import com.baiest.discipline.reminders.Speaker
import com.baiest.discipline.i18n.Strings
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import com.baiest.discipline.BuildConfig
import com.baiest.discipline.R
import com.baiest.discipline.domain.Settings
import com.baiest.discipline.reminders.AlarmScheduler
import com.baiest.discipline.service.SettingsService
import com.baiest.discipline.ui.components.ChoiceChip
import com.baiest.discipline.ui.theme.ThemeMode
import com.baiest.discipline.ui.theme.ThemePrefs
import com.baiest.discipline.ui.components.ListRow
import com.baiest.discipline.ui.components.Pill
import com.baiest.discipline.ui.components.QuestCard
import com.baiest.discipline.ui.components.SectionLabel
import com.baiest.discipline.ui.components.TimeWheel
import com.baiest.discipline.ui.clockLabel
import com.baiest.discipline.ui.theme.Quest
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import org.koin.androidx.compose.koinViewModel
import org.koin.compose.koinInject
import com.baiest.discipline.update.UpdateState
import com.baiest.discipline.update.Updater

class SettingsViewModel(private val settings: SettingsService) : ViewModel() {
    val state: StateFlow<Settings?> = settings.settings.distinctUntilChanged()
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), null)

    fun update(transform: (Settings) -> Settings) = viewModelScope.launch { settings.update(transform) }
}

private sealed interface Editing {
    data object Name : Editing
    data object Sleep : Editing
    data object Wake : Editing
    data object Summary : Editing
    data object NagAfter : Editing
    data object MaxNags : Editing
    data object RecurringNag : Editing
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SettingsScreen(
    vm: SettingsViewModel = koinViewModel(),
    scheduler: AlarmScheduler = koinInject(),
    updater: Updater = koinInject(),
    speaker: Speaker = koinInject(),
    themePrefs: ThemePrefs = koinInject(),
    strings: Strings = koinInject(),
) {
    val scope = rememberCoroutineScope()
    var voiceOn by remember { mutableStateOf(speaker.enabled) }
    var voiceResult by remember { mutableStateOf<Speaker.Result?>(null) }
    fun testVoice() = scope.launch { voiceResult = speaker.say(listOf(strings.speechSample()), force = true) }
    val update by updater.state.collectAsStateWithLifecycle()
    val s by vm.state.collectAsStateWithLifecycle()
    val settings = s ?: return
    val context = LocalContext.current
    var editing by remember { mutableStateOf<Editing?>(null) }
    // Permission states can change in system settings; re-read them whenever we come back.
    var permissions by remember { mutableStateOf(Permissions.read(context, scheduler)) }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { permissions = Permissions.read(context, scheduler) }

    LazyColumn(
        contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 40.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item {
            Text(stringResource(R.string.nav_settings), style = MaterialTheme.typography.headlineLarge)
            Text(stringResource(R.string.settings_subtitle), color = Quest.TextMuted)
        }
        item {
            Group(stringResource(R.string.section_profile)) {
                ListRow("🧙", Quest.Xp, stringResource(R.string.player_name), settings.name.ifBlank { stringResource(R.string.default_player_name) },
                    onClick = { editing = Editing.Name })
            }
        }
        item {
            Group(stringResource(R.string.section_schedule)) {
                ListRow("🌙", Quest.Xp, stringResource(R.string.sleep_time), stringResource(R.string.sleep_time_desc), onClick = { editing = Editing.Sleep }) {
                    Pill(clockLabel(settings.sleepStartHour, 0), Quest.XpLight, Quest.Xp.copy(alpha = 0.2f))
                }
                HorizontalDivider(color = Quest.Outline)
                ListRow("☀️", Quest.Streak, stringResource(R.string.wake_time), stringResource(R.string.wake_time_desc), onClick = { editing = Editing.Wake }) {
                    Pill(clockLabel(settings.sleepEndHour, 0), Quest.Streak, Quest.StreakBg)
                }
                HorizontalDivider(color = Quest.Outline)
                ListRow("📋", Quest.Success, stringResource(R.string.summary_time), stringResource(R.string.summary_time_desc), onClick = { editing = Editing.Summary }) {
                    Pill(clockLabel(settings.reminderHour, settings.reminderMinute), Quest.Success, Quest.SuccessBg)
                }
            }
        }
        item {
            Group(stringResource(R.string.section_reminders)) {
                ListRow("⏱️", Quest.Streak, stringResource(R.string.nag_after), stringResource(R.string.nag_after_desc), onClick = { editing = Editing.NagAfter }) {
                    Pill(stringResource(R.string.minutes_short, settings.nagAfterMinutes), Quest.Text, Quest.SurfaceHigh)
                }
                HorizontalDivider(color = Quest.Outline)
                ListRow("🔁", Quest.Xp, stringResource(R.string.recurring_nag), stringResource(R.string.recurring_nag_desc), onClick = { editing = Editing.RecurringNag }) {
                    Pill(stringResource(R.string.minutes_short, settings.recurringNagIntervalMinutes), Quest.Text, Quest.SurfaceHigh)
                }
                HorizontalDivider(color = Quest.Outline)
                ListRow("📣", Quest.Rescue, stringResource(R.string.max_nags), stringResource(R.string.max_nags_desc), onClick = { editing = Editing.MaxNags }) {
                    Pill("${settings.maxNags}", Quest.Text, Quest.SurfaceHigh)
                }
                HorizontalDivider(color = Quest.Outline)
                ListRow("🗣️", Quest.Water, stringResource(R.string.voice), stringResource(R.string.voice_desc)) {
                    Switch(
                        checked = voiceOn,
                        onCheckedChange = { on ->
                            voiceOn = on
                            speaker.enabled = on
                            if (on) testVoice() else voiceResult = null
                        },
                        colors = SwitchDefaults.colors(checkedTrackColor = Quest.Water, checkedThumbColor = Quest.Night),
                    )
                }
                if (voiceOn) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        TextButton(onClick = { testVoice() }) { Text(stringResource(R.string.voice_test)) }
                        when (voiceResult) {
                            Speaker.Result.MUTED -> Pill(stringResource(R.string.voice_muted), Quest.Streak, Quest.StreakBg)
                            Speaker.Result.NO_VOICE -> Pill(
                                "${stringResource(R.string.voice_missing)} · ${stringResource(R.string.voice_install)}",
                                Quest.Rescue, Quest.RescueBg,
                                onClick = { context.startActivity(speaker.installVoiceIntent()) },
                            )
                            else -> Unit
                        }
                    }
                }
            }
        }
        item {
            Group(stringResource(R.string.section_permissions)) {
                PermissionRow("🔔", stringResource(R.string.perm_notifications), stringResource(R.string.perm_notifications_desc), permissions.notifications) {
                    context.startActivity(Intent(AndroidSettings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(AndroidSettings.EXTRA_APP_PACKAGE, context.packageName))
                }
                HorizontalDivider(color = Quest.Outline)
                PermissionRow("⏰", stringResource(R.string.perm_exact), stringResource(R.string.perm_exact_desc), permissions.exactAlarms) {
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                        context.startActivity(Intent(AndroidSettings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM, Uri.parse("package:${context.packageName}")))
                    }
                }
                HorizontalDivider(color = Quest.Outline)
                PermissionRow("🔋", stringResource(R.string.perm_battery), stringResource(R.string.perm_battery_desc), permissions.batteryUnrestricted) {
                    // Direct "allow?" dialog for this app; the generic list as a fallback.
                    runCatching {
                        context.startActivity(Intent(AndroidSettings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:${context.packageName}")))
                    }.onFailure { context.startActivity(Intent(AndroidSettings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS)) }
                }
                if (Build.MANUFACTURER.lowercase() in AGGRESSIVE_OEMS) {
                    // These phones also need "background activity" / "auto launch" on, which no API can check or set.
                    HorizontalDivider(color = Quest.Outline)
                    ListRow("📱", Quest.Streak, stringResource(R.string.perm_oem), stringResource(R.string.perm_oem_desc), onClick = {
                        context.startActivity(Intent(AndroidSettings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:${context.packageName}")))
                    }) { Pill(stringResource(R.string.open), Quest.Night, Quest.Streak) }
                }
            }
        }
        item {
            Group(stringResource(R.string.section_app)) {
                val mode by themePrefs.mode.collectAsStateWithLifecycle()
                ListRow("🎨", Quest.Xp, stringResource(R.string.theme), stringResource(R.string.theme_desc)) { }
                Row(Modifier.padding(bottom = 12.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    listOf(ThemeMode.SYSTEM to R.string.theme_system, ThemeMode.LIGHT to R.string.theme_light, ThemeMode.DARK to R.string.theme_dark)
                        .forEach { (m, label) -> ChoiceChip(stringResource(label), mode == m, Modifier.weight(1f)) { themePrefs.set(m) } }
                }
                HorizontalDivider(color = Quest.Outline)
                ListRow("🚀", Quest.Xp, stringResource(R.string.check_updates), stringResource(R.string.check_updates_desc), onClick = { updater.check() }) {
                    when (val s = update) {
                        UpdateState.Checking -> Pill(stringResource(R.string.update_checking), Quest.TextMuted, Quest.SurfaceHigh)
                        UpdateState.UpToDate -> Pill(stringResource(R.string.update_up_to_date), Quest.Success, Quest.SuccessBg)
                        is UpdateState.Failed -> if (s.release == null) Pill(stringResource(R.string.update_failed_pill), Quest.Rescue, Quest.RescueBg)
                        is UpdateState.Available -> Pill(stringResource(R.string.update_available_pill, s.release.version), Quest.XpLight, Quest.SurfaceHigh)
                        else -> Unit
                    }
                }
                HorizontalDivider(color = Quest.Outline)
                ListRow("ℹ️", Quest.TextMuted, stringResource(R.string.version), stringResource(R.string.version_desc)) {
                    Pill(BuildConfig.VERSION_NAME, Quest.TextMuted, Quest.SurfaceHigh)
                }
            }
        }
    }

    when (editing) {
        Editing.Name -> NameDialog(settings.name, onDismiss = { editing = null }) { n -> vm.update { it.copy(name = n.trim()) }; editing = null }
        Editing.Sleep -> TimeDialog(settings.sleepStartHour, 0, hourOnly = true, onDismiss = { editing = null }) { h, _ ->
            vm.update { it.copy(sleepStartHour = h) }; editing = null
        }
        Editing.Wake -> TimeDialog(settings.sleepEndHour, 0, hourOnly = true, onDismiss = { editing = null }) { h, _ ->
            vm.update { it.copy(sleepEndHour = h) }; editing = null
        }
        Editing.Summary -> TimeDialog(settings.reminderHour, settings.reminderMinute, hourOnly = false, onDismiss = { editing = null }) { h, m ->
            vm.update { it.copy(reminderHour = h, reminderMinute = m) }; editing = null
        }
        Editing.NagAfter -> OptionsDialog(stringResource(R.string.nag_after), listOf(5, 10, 15, 20, 30, 45, 60), settings.nagAfterMinutes,
            label = { stringResource(R.string.minutes_short, it) }, onDismiss = { editing = null }) { v -> vm.update { it.copy(nagAfterMinutes = v) }; editing = null }
        Editing.RecurringNag -> OptionsDialog(stringResource(R.string.recurring_nag), listOf(30, 60, 90, 120, 180), settings.recurringNagIntervalMinutes,
            label = { stringResource(R.string.minutes_short, it) }, onDismiss = { editing = null }) { v -> vm.update { it.copy(recurringNagIntervalMinutes = v) }; editing = null }
        Editing.MaxNags -> OptionsDialog(stringResource(R.string.max_nags), (1..8).toList(), settings.maxNags,
            label = { "$it" }, onDismiss = { editing = null }) { v -> vm.update { it.copy(maxNags = v) }; editing = null }
        null -> Unit
    }
}

private data class Permissions(val notifications: Boolean, val exactAlarms: Boolean, val batteryUnrestricted: Boolean) {
    companion object {
        fun read(context: Context, scheduler: AlarmScheduler) = Permissions(
            notifications = Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
                ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED,
            exactAlarms = scheduler.canScheduleExact(),
            batteryUnrestricted = context.getSystemService(PowerManager::class.java).isIgnoringBatteryOptimizations(context.packageName),
        )
    }
}

@Composable
private fun Group(title: String, content: @Composable () -> Unit) {
    Column {
        SectionLabel(title)
        QuestCard { content() }
    }
}

/** Brands whose battery savers stop reminders unless background activity is allowed by hand. */
private val AGGRESSIVE_OEMS = setOf("oppo", "realme", "oneplus", "xiaomi", "redmi", "poco", "vivo", "huawei", "honor")

@Composable
private fun PermissionRow(emoji: String, title: String, subtitle: String, granted: Boolean, onFix: () -> Unit) {
    ListRow(emoji, if (granted) Quest.Success else Quest.Streak, title, subtitle, onClick = if (granted) null else onFix) {
        if (granted) Pill(stringResource(R.string.granted), Quest.Success, Quest.SuccessBg)
        else Pill(stringResource(R.string.fix), Quest.Night, Quest.Streak)
    }
}

@Composable
private fun NameDialog(current: String, onDismiss: () -> Unit, onSave: (String) -> Unit) {
    var name by rememberSaveable { mutableStateOf(current) }
    AlertDialog(
        onDismissRequest = onDismiss, containerColor = Quest.Surface,
        title = { Text(stringResource(R.string.player_name)) },
        text = { TextField(name, { name = it }, singleLine = true, placeholder = { Text(stringResource(R.string.default_player_name)) }) },
        confirmButton = { TextButton({ onSave(name) }) { Text(stringResource(R.string.save)) } },
        dismissButton = { TextButton(onDismiss) { Text(stringResource(R.string.cancel)) } },
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun TimeDialog(hour: Int, minute: Int, hourOnly: Boolean, onDismiss: () -> Unit, onSave: (Int, Int) -> Unit) {
    var h by remember { mutableIntStateOf(hour) }
    var m by remember { mutableIntStateOf(minute) }
    AlertDialog(
        onDismissRequest = onDismiss, containerColor = Quest.Surface,
        text = {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                TimeWheel(h, m, { nh, nm -> h = nh; m = nm }, showMinutes = !hourOnly)
                if (hourOnly) Text(stringResource(R.string.hour_only_hint), color = Quest.TextMuted)
            }
        },
        confirmButton = { TextButton({ onSave(h, if (hourOnly) 0 else m) }) { Text(stringResource(R.string.save)) } },
        dismissButton = { TextButton(onDismiss) { Text(stringResource(R.string.cancel)) } },
    )
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun OptionsDialog(
    title: String,
    options: List<Int>,
    current: Int,
    label: @Composable (Int) -> String,
    onDismiss: () -> Unit,
    onSave: (Int) -> Unit,
) {
    var selected by remember { mutableIntStateOf(current) }
    AlertDialog(
        onDismissRequest = onDismiss, containerColor = Quest.Surface,
        title = { Text(title) },
        text = {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                options.forEach { o -> ChoiceChip(label(o), selected == o) { selected = o } }
            }
        },
        confirmButton = { TextButton({ onSave(selected) }) { Text(stringResource(R.string.save)) } },
        dismissButton = { TextButton(onDismiss) { Text(stringResource(R.string.cancel)) } },
    )
}
