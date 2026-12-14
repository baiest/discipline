package com.baiest.discipline.ui

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.DateRange
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.Icon
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Snackbar
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.sp
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import com.baiest.discipline.R
import com.baiest.discipline.domain.Settings
import com.baiest.discipline.service.SettingsService
import com.baiest.discipline.service.StatsService
import com.baiest.discipline.ui.components.QuestTopBar
import com.baiest.discipline.ui.habits.HabitsScreen
import com.baiest.discipline.ui.pomodoro.PomodoroScreen
import com.baiest.discipline.ui.habits.SessionTimerScreen
import com.baiest.discipline.ui.task.AllTasksScreen
import com.baiest.discipline.ui.progress.ProgressScreen
import com.baiest.discipline.ui.settings.SettingsScreen
import com.baiest.discipline.ui.theme.Quest
import com.baiest.discipline.ui.today.TodayScreen
import com.baiest.discipline.ui.update.UpdateDialog
import org.koin.compose.koinInject

private enum class Tab(val route: String, val label: Int, val icon: ImageVector) {
    TODAY("today", R.string.nav_today, Icons.Filled.DateRange),
    HABITS("habits", R.string.nav_habits, Icons.Filled.Refresh),
    PROGRESS("progress", R.string.nav_progress, Icons.Filled.Star),
    SETTINGS("settings", R.string.nav_settings, Icons.Filled.Settings),
}

private const val ROUTE_POMODORO = "pomodoro"
private const val ROUTE_SESSION = "session/{id}"
private const val ROUTE_ALL_TASKS = "tasks"

@Composable
fun DisciplineAppUi(stats: StatsService = koinInject(), settings: SettingsService = koinInject()) {
    val nav = rememberNavController()
    val snackbar = remember { SnackbarHostState() }
    val backStack by nav.currentBackStackEntryAsState()
    val route = backStack?.destination?.route
    val streak by remember { stats.observeSummary() }.collectAsState(initial = null)
    val profile by settings.settings.collectAsState(initial = Settings())
    // Timers (session countdown) take the whole screen: no top bar or tabs.
    val fullScreen = route == ROUTE_SESSION

    fun go(r: String) = nav.navigate(r) {
        popUpTo(nav.graph.findStartDestination().id) { saveState = true }
        launchSingleTop = true
        restoreState = true
    }

    Scaffold(
        containerColor = Quest.Night,
        contentWindowInsets = WindowInsets(0),
        snackbarHost = {
            SnackbarHost(snackbar) { data ->
                Snackbar(data, containerColor = Quest.SurfaceHigh, contentColor = Quest.Text, actionColor = Quest.XpLight, shape = MaterialTheme.shapes.medium)
            }
        },
        topBar = {
            if (!fullScreen) Column(Modifier.statusBarsPadding()) {
                QuestTopBar(streak?.streak ?: 0, initial = profile.name.take(1).uppercase())
            }
        },
        bottomBar = {
            if (!fullScreen) NavigationBar(containerColor = Quest.Surface) {
                Tab.entries.forEach { tab ->
                    val selected = route == tab.route ||
                        (tab == Tab.HABITS && (route == ROUTE_POMODORO || route == ROUTE_SESSION)) ||
                        (tab == Tab.TODAY && route == ROUTE_ALL_TASKS)
                    NavigationBarItem(
                        selected = selected,
                        onClick = { go(tab.route) },
                        icon = { Icon(tab.icon, contentDescription = null) },
                        label = { Text(stringResource(tab.label), style = MaterialTheme.typography.labelLarge.copy(fontSize = 13.sp)) },
                        colors = NavigationBarItemDefaults.colors(
                            selectedIconColor = Quest.Night, selectedTextColor = Quest.XpLight,
                            indicatorColor = Quest.XpLight, unselectedIconColor = Quest.TextMuted, unselectedTextColor = Quest.TextMuted,
                        ),
                    )
                }
            }
        },
    ) { padding ->
        NavHost(nav, startDestination = Tab.TODAY.route, modifier = Modifier.fillMaxSize().padding(padding)) {
            composable(Tab.TODAY.route) {
                TodayScreen(
                    snackbar,
                    onOpenHabits = { go(Tab.HABITS.route) },
                    onOpenAllTasks = { nav.navigate(ROUTE_ALL_TASKS) { launchSingleTop = true } },
                    onOpenSession = { id -> nav.navigate("session/$id") { launchSingleTop = true } },
                    onOpenPomodoro = { nav.navigate(ROUTE_POMODORO) { launchSingleTop = true } },
                )
            }
            composable(ROUTE_ALL_TASKS) { AllTasksScreen(snackbar, onClose = { nav.popBackStack() }) }
            composable(Tab.HABITS.route) {
                HabitsScreen(
                    snackbar,
                    onOpenPomodoro = { nav.navigate(ROUTE_POMODORO) { launchSingleTop = true } },
                    onOpenSession = { id -> nav.navigate("session/$id") { launchSingleTop = true } },
                )
            }
            composable(Tab.PROGRESS.route) { ProgressScreen() }
            composable(Tab.SETTINGS.route) { SettingsScreen() }
            composable(ROUTE_POMODORO) { PomodoroScreen(onClose = { nav.popBackStack() }) }
            composable(ROUTE_SESSION) { entry ->
                val id = entry.arguments?.getString("id")?.toLongOrNull() ?: return@composable
                SessionTimerScreen(id, onClose = { nav.popBackStack() })
            }
        }
    }
    UpdateDialog()
}
