package com.baiest.discipline.ui

import androidx.compose.animation.AnimatedContentTransitionScope
import androidx.compose.animation.AnimatedContentTransitionScope.SlideDirection
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.spring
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
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Snackbar
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.IntOffset
import androidx.navigation.NavBackStackEntry
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import com.baiest.discipline.R
import com.baiest.discipline.domain.Settings
import com.baiest.discipline.service.SettingsService
import com.baiest.discipline.service.StatsService
import com.baiest.discipline.ui.components.DropNavBar
import com.baiest.discipline.ui.components.DropNavItem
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

/** Left-to-right place of a screen: tabs in bar order, a detail screen just right of its tab. */
private fun order(route: String?): Float = when (route) {
    Tab.TODAY.route -> 0f
    ROUTE_ALL_TASKS -> 0.5f
    Tab.HABITS.route -> 1f
    ROUTE_POMODORO, ROUTE_SESSION -> 1.5f
    Tab.PROGRESS.route -> 2f
    Tab.SETTINGS.route -> 3f
    else -> 0f
}

private val slideSpec = spring(dampingRatio = 1f, stiffness = 420f, visibilityThreshold = IntOffset(1, 1))

/** Screens slide like pages: moving right in the order comes in from the right, back from the left. */
private fun AnimatedContentTransitionScope<NavBackStackEntry>.direction(): SlideDirection =
    if (order(targetState.destination.route) >= order(initialState.destination.route)) SlideDirection.Start
    else SlideDirection.End

private fun AnimatedContentTransitionScope<NavBackStackEntry>.slideIn(): EnterTransition =
    slideIntoContainer(direction(), slideSpec)

private fun AnimatedContentTransitionScope<NavBackStackEntry>.slideOut(): ExitTransition =
    slideOutOfContainer(direction(), slideSpec)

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
            if (!fullScreen) {
                val items = Tab.entries.map { DropNavItem(stringResource(it.label), it.icon) }
                DropNavBar(
                    items = items,
                    selected = order(route).toInt().coerceIn(0, Tab.entries.lastIndex),
                    onSelect = { go(Tab.entries[it].route) },
                )
            }
        },
    ) { padding ->
        NavHost(
            nav,
            startDestination = Tab.TODAY.route,
            modifier = Modifier.fillMaxSize().padding(padding),
            enterTransition = { slideIn() },
            exitTransition = { slideOut() },
            popEnterTransition = { slideIn() },
            popExitTransition = { slideOut() },
        ) {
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
