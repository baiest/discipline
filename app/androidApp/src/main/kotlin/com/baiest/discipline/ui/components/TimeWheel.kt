package com.baiest.discipline.ui.components

import android.text.format.DateFormat
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.layout.offset
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import java.text.DateFormatSymbols
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.snapping.rememberSnapFlingBehavior
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.baiest.discipline.ui.theme.Quest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.drop
import kotlin.math.abs

private val RowHeight = 48.dp
private const val VISIBLE = 5
private const val HALF = VISIBLE / 2

/**
 * 24-hour time picker as two scroll wheels (hours, minutes) over a highlighted band.
 * Minutes move in [minuteStep]; an initial minute off the step snaps to the nearest one.
 * With [showMinutes] false only the hour wheel is shown and minute is reported as 0.
 * Follows the phone's 12/24-hour setting: on 12-hour phones the hour wheel runs 1–12 next to an a. m./p. m. switch.
 */
@Composable
fun TimeWheel(
    hour: Int,
    minute: Int,
    onChange: (hour: Int, minute: Int) -> Unit,
    modifier: Modifier = Modifier,
    minuteStep: Int = 5,
    showMinutes: Boolean = true,
    background: Color = Quest.Surface,
    use24h: Boolean = DateFormat.is24HourFormat(LocalContext.current),
) {
    val hours = remember(use24h) { if (use24h) (0..23).toList() else (1..12).toList() }
    val pm = hour >= 12
    val shownHour = if (use24h) hour else (hour % 12).let { if (it == 0) 12 else it }
    val minutes = remember(minuteStep) { (0 until 60 step minuteStep).toList() }
    val snappedMinute = minutes.minBy { abs(it - minute) }
    val current by rememberUpdatedState(hour to snappedMinute)
    val emit by rememberUpdatedState(onChange)
    // Report the snapped minute once so callers never save an off-step value.
    LaunchedEffect(Unit) { if (snappedMinute != minute || !showMinutes) emit(hour, if (showMinutes) snappedMinute else 0) }

    Box(modifier.fillMaxWidth().height(RowHeight * VISIBLE), contentAlignment = Alignment.Center) {
        // The band hugs the wheels (hours, minutes and a. m./p. m.) so every selected value sits inside it.
        Box {
            val band = RoundedCornerShape(16.dp)
            Box(
                Modifier.matchParentSize().padding(vertical = RowHeight * HALF)
                    .background(Quest.SurfaceHigh, band)
                    .border(1.5.dp, Quest.Xp.copy(alpha = 0.7f), band),
            )
        Row(Modifier.padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            Wheel(hours, shownHour, pad = use24h) { v ->
                val h = if (use24h) v else (v % 12) + if (current.first >= 12) 12 else 0
                emit(h, if (showMinutes) current.second else 0)
            }
            if (showMinutes) {
                Text(":", fontSize = 32.sp, fontWeight = FontWeight.Bold, color = Quest.XpLight, modifier = Modifier.padding(horizontal = 6.dp))
                Wheel(minutes, snappedMinute) { emit(current.first, it) }
            }
            if (!use24h) {
                AmPm(pm) { wantPm ->
                    val h = current.first
                    if (wantPm != (h >= 12)) emit(if (wantPm) h + 12 else h - 12, if (showMinutes) current.second else 0)
                }
            }
        }
        }
        // Fade the rows above and below the band into the dialog background.
        Box(
            Modifier.fillMaxSize().background(
                Brush.verticalGradient(
                    0f to background, 0.3f to background.copy(alpha = 0f),
                    0.7f to background.copy(alpha = 0f), 1f to background,
                ),
            ),
        )
    }
}

/**
 * a. m. / p. m. as a two-row mini wheel: the chosen one slides into the centre row (inside the band),
 * the other sits just above or below it. Tap either to switch. Labels come from the device locale.
 */
@Composable
private fun AmPm(pm: Boolean, onChange: (Boolean) -> Unit) {
    val labels = remember { DateFormatSymbols.getInstance().amPmStrings }
    val shift by animateDpAsState(if (pm) -RowHeight / 2 else RowHeight / 2, label = "ampm")
    Box(Modifier.width(76.dp).height(RowHeight * VISIBLE), contentAlignment = Alignment.Center) {
        Column(Modifier.offset(y = shift)) {
            listOf(false, true).forEach { isPm ->
                val selected = isPm == pm
                Box(
                    Modifier.height(RowHeight).fillMaxWidth().clip(RoundedCornerShape(12.dp)).clickable { onChange(isPm) },
                    contentAlignment = Alignment.Center,
                ) {
                    Text(
                        labels[if (isPm) 1 else 0],
                        fontSize = if (selected) 20.sp else 16.sp,
                        fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium,
                        color = if (selected) Quest.Text else Quest.TextMuted,
                        maxLines = 1,
                    )
                }
            }
        }
    }
}

@Composable
private fun Wheel(values: List<Int>, selected: Int, pad: Boolean = true, onSelect: (Int) -> Unit) {
    val size = values.size
    // A long list centred on the middle loop so the wheel feels endless both ways.
    val loops = 400
    val start = size * (loops / 2) + values.indexOf(selected).coerceAtLeast(0) - HALF
    val state = rememberLazyListState(start)
    val rowPx = with(LocalDensity.current) { RowHeight.toPx() }
    val center by remember {
        derivedStateOf {
            val extra = if (state.firstVisibleItemScrollOffset > rowPx / 2) 1 else 0
            state.firstVisibleItemIndex + HALF + extra
        }
    }
    val haptics = LocalHapticFeedback.current
    val select by rememberUpdatedState(onSelect)
    LaunchedEffect(state) {
        snapshotFlow { center }.distinctUntilChanged().drop(1).collect {
            haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
            select(values[it % size])
        }
    }
    LazyColumn(
        state = state,
        flingBehavior = rememberSnapFlingBehavior(state),
        modifier = Modifier.width(76.dp).height(RowHeight * VISIBLE),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        items(size * loops) { index ->
            val distance = abs(index - center)
            Box(Modifier.height(RowHeight).fillMaxWidth(), contentAlignment = Alignment.Center) {
                Text(
                    if (pad) "%02d".format(values[index % size]) else "${values[index % size]}",
                    fontSize = if (distance == 0) 32.sp else 24.sp,
                    fontWeight = if (distance == 0) FontWeight.Bold else FontWeight.Medium,
                    color = if (distance == 0) Quest.Text else Quest.TextMuted,
                    modifier = Modifier.alpha(if (distance <= 1) 1f else 0.5f),
                )
            }
        }
    }
}
