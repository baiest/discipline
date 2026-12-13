package com.baiest.discipline

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.lifecycle.lifecycleScope
import com.baiest.discipline.reminders.AlarmScheduler
import com.baiest.discipline.ui.DisciplineAppUi
import com.baiest.discipline.ui.theme.QuestTheme
import com.baiest.discipline.update.Updater
import kotlinx.coroutines.launch
import org.koin.android.ext.android.inject

class MainActivity : ComponentActivity() {
    private val scheduler: AlarmScheduler by inject()
    private val updater: Updater by inject()
    private val notificationPermission =
        registerForActivityResult(ActivityResultContracts.RequestPermission()) { /* reminders degrade silently if denied */ }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        askNotificationPermission()
        setContent { QuestTheme { DisciplineAppUi() } }
    }

    override fun onResume() {
        super.onResume()
        // Catch up on anything due while the app was in the background (e.g. a missed alarm).
        lifecycleScope.launch { scheduler.tickAndReschedule() }
        updater.onResume()
    }

    private fun askNotificationPermission() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED) return
        notificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
    }
}
