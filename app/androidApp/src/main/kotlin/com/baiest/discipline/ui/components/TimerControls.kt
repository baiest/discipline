package com.baiest.discipline.ui.components

import androidx.compose.animation.Crossfade
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.baiest.discipline.ui.theme.Quest

/** A secondary action next to the play/pause button. */
class TimerAction(val icon: ImageVector, val label: String, val onClick: () -> Unit)

private val MAIN_SIZE = 92.dp
private val SIDE_SIZE = 60.dp

/**
 * Player-style controls: a big round play/pause button in the middle, optional actions at its sides.
 * An absent side keeps its space, so the main button never moves between states.
 */
@Composable
fun TimerControls(
    counting: Boolean,
    label: String,
    tint: Color,
    onToggle: () -> Unit,
    start: TimerAction? = null,
    end: TimerAction? = null,
) {
    Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.Top) {
        SideAction(start)
        Control(label, MAIN_SIZE, tint, Quest.Text, onToggle) {
            Crossfade(counting, label = "playPause") { if (it) PauseIcon() else Icon(Icons.Filled.PlayArrow, null, Modifier.size(48.dp), tint = Quest.Night) }
        }
        SideAction(end)
    }
}

@Composable
private fun SideAction(action: TimerAction?) {
    if (action == null) Spacer(Modifier.width(MAIN_SIZE))
    else Control(action.label, SIDE_SIZE, Quest.Surface, Quest.TextMuted, action.onClick) {
        Icon(action.icon, null, Modifier.size(26.dp), tint = Quest.TextMuted)
    }
}

/** Round button with its label below; screen readers get the label from the button. */
@Composable
private fun Control(label: String, size: Dp, color: Color, labelColor: Color, onClick: () -> Unit, icon: @Composable () -> Unit) {
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        Box(Modifier.width(MAIN_SIZE).height(MAIN_SIZE), contentAlignment = Alignment.Center) {
            Box(
                Modifier.size(size).clip(CircleShape).background(color).clickable(role = Role.Button, onClick = onClick)
                    .semantics { contentDescription = label },
                contentAlignment = Alignment.Center,
            ) { icon() }
        }
        Spacer(Modifier.height(8.dp))
        Text(label, Modifier.clearAndSetSemantics {}, color = labelColor, style = MaterialTheme.typography.labelLarge, maxLines = 1, softWrap = false)
    }
}

/** Two rounded bars: the core icon set has no pause icon. */
@Composable
private fun PauseIcon() {
    val color = Quest.Night
    Canvas(Modifier.size(48.dp)) {
        val bar = Size(size.width * 0.2f, size.height * 0.62f)
        val top = (size.height - bar.height) / 2
        val radius = CornerRadius(bar.width * 0.35f)
        listOf(0.22f, 0.58f).forEach { x -> drawRoundRect(color, Offset(size.width * x, top), bar, radius) }
    }
}
