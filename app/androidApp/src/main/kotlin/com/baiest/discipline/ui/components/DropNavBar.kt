package com.baiest.discipline.ui.components

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.selectable
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.baiest.discipline.ui.theme.Quest
import kotlinx.coroutines.launch
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.acos
import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.sin
import kotlin.math.max
import kotlin.math.min

/** One entry of [DropNavBar]. */
class DropNavItem(val label: String, val icon: ImageVector)

private val BarHeight = 72.dp
private val DropRadius = 22.dp
private val IconCenterY = 26.dp

/**
 * Bottom navigation whose selection is a liquid drop: when the selection changes the drop's
 * front races to the new tab while its back lags behind on a softer spring. The two are joined
 * like metaballs (smooth tangent curves, a neck that pinches and can snap so a droplet trails
 * behind), the drop thins with speed, then pulls itself together and wobbles back round.
 */
@Composable
fun DropNavBar(items: List<DropNavItem>, selected: Int, onSelect: (Int) -> Unit, modifier: Modifier = Modifier) {
    val haptics = LocalHapticFeedback.current
    val density = LocalDensity.current
    val dropColor = Quest.XpLight
    val dropHighlight = lerp(dropColor, Color.White, 0.22f)
    Box(modifier.fillMaxWidth().background(Quest.Surface).navigationBarsPadding()) {
        BoxWithConstraints(Modifier.fillMaxWidth().height(BarHeight)) {
            val slot = with(density) { maxWidth.toPx() } / items.size
            fun centerOf(i: Int) = slot * (i + 0.5f)
            val dropPx = with(density) { DropRadius.toPx() }
            // The front edge is quick and a little bouncy; the back edge is slow and heavy.
            val head = remember { Animatable(Float.NaN) }
            val tail = remember { Animatable(Float.NaN) }
            LaunchedEffect(selected, slot) {
                val target = centerOf(selected.coerceIn(0, items.lastIndex))
                if (head.value.isNaN()) {
                    head.snapTo(target); tail.snapTo(target)
                    return@LaunchedEffect
                }
                launch { head.animateTo(target, spring(dampingRatio = 0.68f, stiffness = 520f)) }
                launch { tail.animateTo(target, spring(dampingRatio = 0.8f, stiffness = 230f)) }
            }
            Canvas(Modifier.fillMaxSize()) {
                if (head.value.isNaN()) return@Canvas
                val r = DropRadius.toPx()
                val cy = IconCenterY.toPx()
                val h = head.value
                val t = tail.value
                // The farther the back lags, the smaller it gets: a droplet trailing the drop.
                val stretch = (abs(h - t) / (slot * 1.4f)).coerceIn(0f, 1f)
                val tailR = r * (1f - 0.5f * stretch)
                // Squash and stretch: the faster the drop moves, the thinner it gets; when it
                // brakes it springs back round, so the overshoot reads as a jelly wobble.
                val squeeze = (abs(head.velocity) / 9000f).coerceIn(0f, 0.24f)
                val brush = Brush.verticalGradient(listOf(dropHighlight, dropColor), startY = cy - r, endY = cy + r)
                withTransform({ scale(1f + squeeze * 0.5f, 1f - squeeze, pivot = Offset(h, cy)) }) {
                    drawCircle(brush, r, Offset(h, cy))
                    drawCircle(brush, tailR, Offset(t, cy))
                    metaball(Offset(h, cy), r, Offset(t, cy), tailR)?.let { drawPath(it, brush) }
                }
            }
            Row(Modifier.fillMaxSize()) {
                items.forEachIndexed { i, item ->
                    val active = i == selected
                    // The icon turns light only while the drop is actually under it, so it never
                    // vanishes against the bar before the drop arrives (and flickers as it passes).
                    val covered = !head.value.isNaN() &&
                        centerOf(i) in (min(head.value, tail.value) - dropPx * 0.6f)..(max(head.value, tail.value) + dropPx * 0.6f)
                    val tint by animateColorAsState(
                        if (covered) Quest.Night else Quest.TextMuted,
                        tween(120),
                        label = "navIcon",
                    )
                    val text by animateColorAsState(if (active) Quest.XpLight else Quest.TextMuted, label = "navLabel")
                    val lift by animateFloatAsState(
                        if (active) 1.12f else 1f,
                        spring(dampingRatio = 0.45f, stiffness = Spring.StiffnessMediumLow),
                        label = "navLift",
                    )
                    Column(
                        Modifier
                            .weight(1f)
                            .fillMaxSize()
                            .selectable(
                                selected = active,
                                role = Role.Tab,
                                interactionSource = remember { MutableInteractionSource() },
                                indication = null,
                            ) {
                                if (!active) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                onSelect(i)
                            },
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Spacer(Modifier.height(IconCenterY - 12.dp))
                        Icon(
                            item.icon,
                            contentDescription = null,
                            tint = tint,
                            modifier = Modifier.size(24.dp).graphicsLayer { scaleX = lift; scaleY = lift },
                        )
                        Text(
                            item.label,
                            color = text,
                            style = MaterialTheme.typography.labelLarge.copy(fontSize = 13.sp),
                            modifier = Modifier.padding(top = 14.dp),
                        )
                    }
                }
            }
        }
    }
}

private fun polar(c: Offset, angle: Float, radius: Float) = Offset(c.x + cos(angle) * radius, c.y + sin(angle) * radius)

/**
 * The gooey bridge between two circles (metaball technique): curves leave each circle along
 * its tangent and pinch in the middle. Null when the circles overlap fully or are too far
 * apart, in which case the small one is a loose droplet.
 */
private fun metaball(c1: Offset, r1: Float, c2: Offset, r2: Float, v: Float = 0.5f, handle: Float = 2.4f): Path? {
    val d = (c1 - c2).getDistance()
    val maxDist = r1 + r2 * 3f
    if (r1 <= 0f || r2 <= 0f || d > maxDist || d <= abs(r1 - r2)) return null
    val u1 = if (d < r1 + r2) acos((r1 * r1 + d * d - r2 * r2) / (2 * r1 * d)) else 0f
    val u2 = if (d < r1 + r2) acos((r2 * r2 + d * d - r1 * r1) / (2 * r2 * d)) else 0f
    val between = atan2(c2.y - c1.y, c2.x - c1.x)
    val spread = acos((r1 - r2) / d)
    val pi = PI.toFloat()
    val a1 = between + u1 + (spread - u1) * v
    val a2 = between - u1 - (spread - u1) * v
    val a3 = between + pi - u2 - (pi - u2 - spread) * v
    val a4 = between - pi + u2 + (pi - u2 - spread) * v
    val p1 = polar(c1, a1, r1)
    val p2 = polar(c1, a2, r1)
    val p3 = polar(c2, a3, r2)
    val p4 = polar(c2, a4, r2)
    // Handles shrink as the circles near each other so the join stays smooth when merging.
    val base = minOf(v * handle, (p1 - p3).getDistance() / (r1 + r2))
    val k = base * minOf(1f, d * 2 / (r1 + r2))
    val h1 = polar(p1, a1 - pi / 2, r1 * k)
    val h2 = polar(p2, a2 + pi / 2, r1 * k)
    val h3 = polar(p3, a3 + pi / 2, r2 * k)
    val h4 = polar(p4, a4 - pi / 2, r2 * k)
    return Path().apply {
        moveTo(p1.x, p1.y)
        cubicTo(h1.x, h1.y, h3.x, h3.y, p3.x, p3.y)
        lineTo(p4.x, p4.y)
        cubicTo(h4.x, h4.y, h2.x, h2.y, p2.x, p2.y)
        close()
    }
}
