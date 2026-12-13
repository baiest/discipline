package com.baiest.discipline

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.sp
import com.baiest.discipline.service.StatsService
import org.koin.compose.koinInject

/** Placeholder entry point; the real UI arrives in the feat/app-ui PR. */
class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent { Placeholder() }
    }
}

@Composable
private fun Placeholder(stats: StatsService = koinInject()) {
    val summary by stats.observeSummary().collectAsState(initial = null)
    Column(
        Modifier.fillMaxSize().background(Color(0xFF12101A)),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text("Discipline Quest", color = Color(0xFFF5F3FF), fontSize = 28.sp)
        Text("Nivel ${summary?.level?.level ?: 1} · ${summary?.points ?: 0} XP", color = Color(0xFFB6A0FF), fontSize = 18.sp)
    }
}
