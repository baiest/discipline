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
import androidx.compose.ui.graphics.Path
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
import kotlin.math.abs
import kotlin.math.max
import kotlin.math.min

/** One entry of [DropNavBar]. */
class DropNavItem(val label: String, val icon: ImageVector)

private val BarHeight = 72.dp
private val DropRadius = 22.dp
private val IconCenterY = 26.dp

/**
 * Bottom navigation whose selection is a liquid drop: when the selection changes the drop's
 * front races to the new tab while its back lags behind on a softer spring, so it stretches
 * into a blob with a thin neck, then pulls itself together and wobbles back into a round drop
 * behind the new icon.
 */
@Composable
fun DropNavBar(items: List<DropNavItem>, selected: Int, onSelect: (Int) -> Unit, modifier: Modifier = Modifier) {
    val haptics = LocalHapticFeedback.current
    val density = LocalDensity.current
    val dropColor = Quest.XpLight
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
                val gap = abs(h - t)
                // The farther apart, the more the back thins out and the neck pinches.
                val stretch = (gap / (slot * 1.6f)).coerceIn(0f, 1f)
                val tailR = r * (1f - 0.55f * stretch)
                val headR = r * (1f - 0.08f * stretch)
                drawCircle(dropColor, headR, Offset(h, cy))
                drawCircle(dropColor, tailR, Offset(t, cy))
                if (gap > 1f) {
                    val neck = tailR * (1f - 0.7f * stretch)
                    val mid = (h + t) / 2f
                    val bridge = Path().apply {
                        moveTo(t, cy - tailR)
                        quadraticTo(mid, cy - neck, h, cy - headR)
                        lineTo(h, cy + headR)
                        quadraticTo(mid, cy + neck, t, cy + tailR)
                        close()
                    }
                    drawPath(bridge, dropColor)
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
