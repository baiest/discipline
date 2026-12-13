package com.baiest.discipline

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.content.ContextCompat
import com.baiest.discipline.domain.Recurrence
import com.baiest.discipline.service.StatsService
import com.baiest.discipline.service.TaskService
import kotlinx.coroutines.launch
import kotlinx.datetime.Clock
import org.koin.compose.koinInject
import kotlin.time.Duration.Companion.minutes

/** Placeholder entry point; the real UI arrives in the feat/app-ui PR. */
class MainActivity : ComponentActivity() {
    private val notificationPermission =
        registerForActivityResult(ActivityResultContracts.RequestPermission()) { /* reminders degrade silently if denied */ }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        askNotificationPermission()
        setContent { Placeholder() }
    }

    private fun askNotificationPermission() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED) return
        notificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
    }
}

@Composable
private fun Placeholder(stats: StatsService = koinInject(), tasks: TaskService = koinInject()) {
    val summary by stats.observeSummary().collectAsState(initial = null)
    val scope = rememberCoroutineScope()
    Column(
        Modifier.fillMaxSize().background(Color(0xFF12101A)),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(stringResource(R.string.placeholder_title), color = Color(0xFFF5F3FF), fontSize = 28.sp)
        Text(stringResource(R.string.placeholder_level, summary?.level?.level ?: 1, summary?.points ?: 0), color = Color(0xFFB6A0FF), fontSize = 18.sp)
        if (BuildConfig.DEBUG) {
            Spacer(Modifier.height(24.dp))
            // Debug-only: lets us exercise the alarm → notification → action loop before the real UI exists.
            val testTitle = stringResource(R.string.debug_test_task_title)
            Button(onClick = {
                scope.launch { tasks.create(testTitle, 10, Clock.System.now() + 1.minutes, Recurrence.NONE) }
            }) { Text(stringResource(R.string.debug_test_reminder)) }
        }
    }
}
