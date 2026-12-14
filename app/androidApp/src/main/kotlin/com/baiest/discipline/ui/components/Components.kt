package com.baiest.discipline.ui.components

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.sp
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.baiest.discipline.R
import com.baiest.discipline.ui.theme.Quest

/** Rounded dark card used across all screens. */
@Composable
fun QuestCard(
    modifier: Modifier = Modifier,
    background: Color = Quest.Surface,
    border: Color? = null,
    onClick: (() -> Unit)? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    val shape = MaterialTheme.shapes.large
    var m = modifier.fillMaxWidth().clip(shape).background(background)
    if (border != null) m = m.border(1.5.dp, border, shape)
    if (onClick != null) m = m.clickable(onClick = onClick)
    Column(m.padding(20.dp), content = content)
}

/** Small rounded label ("+10 XP", "Nivel 7"). */
@Composable
fun Pill(
    text: String,
    color: Color,
    background: Color,
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null,
) {
    var m = modifier.clip(CircleShape).background(background)
    if (onClick != null) m = m.clickable(onClick = onClick)
    Text(
        text, color = color, style = MaterialTheme.typography.labelLarge,
        modifier = m.padding(horizontal = 14.dp, vertical = 7.dp), maxLines = 2, overflow = TextOverflow.Ellipsis,
    )
}

/**
 * Number stepper: − value + inside one rounded box, so it reads as a single control.
 * [value] is the text in the middle (e.g. "8 vasos" or "Sin meta").
 */
@Composable
fun Stepper(
    value: String,
    onMinus: () -> Unit,
    onPlus: () -> Unit,
    modifier: Modifier = Modifier,
    minusEnabled: Boolean = true,
    plusEnabled: Boolean = true,
    tint: Color = Quest.XpLight,
) {
    Row(
        modifier.clip(RoundedCornerShape(16.dp)).background(Quest.SurfaceHigh).padding(4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        StepButton("−", minusEnabled, tint, onMinus)
        Text(
            value, style = MaterialTheme.typography.titleMedium, maxLines = 1,
            modifier = Modifier.padding(horizontal = 12.dp).widthIn(min = 72.dp),
            textAlign = TextAlign.Center,
        )
        StepButton("+", plusEnabled, tint, onPlus)
    }
}

@Composable
private fun StepButton(label: String, enabled: Boolean, tint: Color, onClick: () -> Unit) {
    Box(
        Modifier.size(44.dp).clip(RoundedCornerShape(12.dp))
            .background(if (enabled) tint.copy(alpha = 0.18f) else Color.Transparent)
            .clickable(enabled = enabled, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Text(label, fontSize = 24.sp, fontWeight = FontWeight.Bold, color = if (enabled) tint else Quest.Outline)
    }
}

/** Selectable chip matching the "Nueva misión" design: outlined in purple when selected. */
@Composable
fun ChoiceChip(text: String, selected: Boolean, modifier: Modifier = Modifier, onClick: () -> Unit) {
    val shape = RoundedCornerShape(18.dp)
    Box(
        modifier
            .clip(shape)
            .background(if (selected) Quest.Xp.copy(alpha = 0.22f) else Quest.SurfaceHigh)
            .then(if (selected) Modifier.border(2.dp, Quest.Xp, shape) else Modifier)
            .clickable(onClick = onClick)
            .padding(horizontal = 18.dp, vertical = 14.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            text, style = MaterialTheme.typography.labelLarge, maxLines = 1,
            color = if (selected) Quest.XpLight else Quest.TextMuted,
        )
    }
}

/** Gradient XP bar. */
@Composable
fun XpBar(progress: Float, modifier: Modifier = Modifier, color: Color = Quest.Xp, height: Dp = 10.dp) {
    val animated by animateFloatAsState(progress.coerceIn(0f, 1f), tween(700), label = "xp")
    Box(modifier.fillMaxWidth().height(height).clip(CircleShape).background(Quest.SurfaceHigh)) {
        Box(
            Modifier
                .fillMaxWidth(animated)
                .height(height)
                .clip(CircleShape)
                .background(Brush.horizontalGradient(listOf(color, Quest.XpLight))),
        )
    }
}

/** Circular progress ring with content in the middle. */
@Composable
fun ProgressRing(
    progress: Float,
    color: Color,
    modifier: Modifier = Modifier,
    size: Dp = 120.dp,
    stroke: Dp = 12.dp,
    content: @Composable () -> Unit,
) {
    val animated by animateFloatAsState(progress.coerceIn(0f, 1f), tween(700), label = "ring")
    Box(modifier.size(size), contentAlignment = Alignment.Center) {
        Canvas(Modifier.size(size)) {
            val w = stroke.toPx()
            val inset = w / 2
            val arcSize = androidx.compose.ui.geometry.Size(this.size.width - w, this.size.height - w)
            drawArc(Quest.SurfaceHigh, 0f, 360f, false, Offset(inset, inset), arcSize, style = Stroke(w))
            drawArc(color, -90f, 360f * animated, false, Offset(inset, inset), arcSize, style = Stroke(w, cap = StrokeCap.Round))
        }
        content()
    }
}

/** App bar: title on the left, streak chip on the right. */
@Composable
fun QuestTopBar(streak: Int, modifier: Modifier = Modifier, initial: String = "") {
    Row(
        modifier.fillMaxWidth().background(Quest.Surface.copy(alpha = 0.6f)).padding(horizontal = 20.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier.size(44.dp).clip(CircleShape)
                .background(Brush.linearGradient(listOf(Quest.Xp, Quest.Reading)))
                .border(2.dp, Quest.XpLight, CircleShape),
            contentAlignment = Alignment.Center,
        ) {
            Text(initial.ifBlank { "⚡" }, style = MaterialTheme.typography.titleMedium, color = Color.White)
        }
        Spacer(Modifier.size(14.dp))
        Text(
            stringResource(R.string.app_title), style = MaterialTheme.typography.titleLarge,
            modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis,
        )
        Pill(stringResource(R.string.streak_chip, streak), Quest.Streak, Quest.StreakBg)
    }
}

/** Uppercase section header ("RECOMPENSA XP"). */
@Composable
fun SectionLabel(text: String, modifier: Modifier = Modifier, color: Color = Quest.TextMuted) {
    Text(text.uppercase(), style = MaterialTheme.typography.labelMedium, color = color, modifier = modifier.padding(vertical = 8.dp))
}

/** Emoji inside a tinted rounded square, used as a leading icon. */
@Composable
fun EmojiBadge(emoji: String, tint: Color, size: Dp = 48.dp) {
    Box(
        Modifier.size(size).clip(RoundedCornerShape(14.dp)).background(tint.copy(alpha = 0.18f)),
        contentAlignment = Alignment.Center,
    ) { Text(emoji, style = MaterialTheme.typography.titleLarge) }
}

/** Settings-style row: badge, title + subtitle, trailing slot. */
@Composable
fun ListRow(
    emoji: String,
    tint: Color,
    title: String,
    subtitle: String? = null,
    onClick: (() -> Unit)? = null,
    trailing: @Composable RowScope.() -> Unit = {},
) {
    Row(
        Modifier.fillMaxWidth()
            .then(if (onClick != null) Modifier.clickable(onClick = onClick) else Modifier)
            .padding(vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        EmojiBadge(emoji, tint)
        Column(Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.titleMedium)
            if (subtitle != null) Text(subtitle, style = MaterialTheme.typography.bodyMedium, color = Quest.TextMuted)
        }
        trailing()
    }
}
