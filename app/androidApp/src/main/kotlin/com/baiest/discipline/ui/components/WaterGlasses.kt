package com.baiest.discipline.ui.components

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.clipPath
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlin.math.PI
import kotlin.math.sin

/**
 * Today's water as a row of glasses. Logging a glass drops a drop into the next empty one, the
 * water rises with a wave that settles, the glass bounces and "+N XP" floats up from it; undoing
 * drains the last glass.
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun WaterGlasses(count: Int, goal: Int, color: Color, xpLabel: String, modifier: Modifier = Modifier) {
    // Which glass was just filled, so only that one plays the XP float.
    var celebrate by remember { mutableIntStateOf(-1) }
    var last by remember { mutableIntStateOf(count) }
    LaunchedEffect(count) {
        if (count > last) celebrate = count - 1
        last = count
    }
    val glasses = maxOf(goal, count)
    FlowRow(modifier, horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        repeat(glasses) { i ->
            Glass(filled = i < count, color = color, celebrate = celebrate == i, xpLabel = xpLabel, onCelebrated = { if (celebrate == i) celebrate = -1 })
        }
    }
}

@Composable
private fun Glass(filled: Boolean, color: Color, celebrate: Boolean, xpLabel: String, onCelebrated: () -> Unit) {
    val level = remember { Animatable(if (filled) 1f else 0f) }
    val drop = remember { Animatable(-1f) } // -1: no drop; 0..1: falling
    val slosh = remember { Animatable(0f) }
    val bounce = remember { Animatable(1f) }
    val xp = remember { Animatable(-1f) }
    LaunchedEffect(filled) {
        if (filled && level.value < 1f) {
            drop.snapTo(0f)
            drop.animateTo(1f, tween(260, easing = androidx.compose.animation.core.FastOutLinearInEasing))
            drop.snapTo(-1f)
            launch { bounce.snapTo(0.86f); bounce.animateTo(1f, spring(dampingRatio = 0.35f, stiffness = Spring.StiffnessMedium)) }
            launch { slosh.snapTo(1f); slosh.animateTo(0f, tween(1400)) }
            level.animateTo(1f, tween(520, easing = FastOutSlowInEasing))
        } else if (!filled && level.value > 0f) {
            drop.snapTo(-1f)
            level.animateTo(0f, tween(380, easing = FastOutSlowInEasing))
        }
    }
    LaunchedEffect(celebrate) {
        if (celebrate) {
            // Wait for the drop to land before the reward floats up.
            delay(380)
            xp.snapTo(0f)
            xp.animateTo(1f, tween(1100))
            xp.snapTo(-1f)
            onCelebrated()
        }
    }
    val waves = rememberInfiniteTransition(label = "glassWave")
    val phase by waves.animateFloat(0f, (2 * PI).toFloat(), infiniteRepeatable(tween(1200, easing = LinearEasing)), label = "phase")

    Box(Modifier.size(width = 26.dp, height = 34.dp), contentAlignment = Alignment.BottomCenter) {
        Canvas(Modifier.fillMaxSize().graphicsLayer { scaleX = bounce.value; scaleY = 2f - bounce.value; transformOrigin = androidx.compose.ui.graphics.TransformOrigin(0.5f, 1f) }) {
            val w = size.width
            val h = size.height
            val top = h * 0.16f
            // A tumbler: wider at the rim, rounded at the base.
            val glass = Path().apply {
                moveTo(w * 0.08f, top)
                lineTo(w * 0.92f, top)
                lineTo(w * 0.8f, h - 3f)
                quadraticTo(w * 0.79f, h, w * 0.72f, h)
                lineTo(w * 0.28f, h)
                quadraticTo(w * 0.21f, h, w * 0.2f, h - 3f)
                close()
            }
            drawPath(glass, color.copy(alpha = 0.10f))
            val lv = level.value
            if (lv > 0.001f) {
                clipPath(glass) {
                    val surface = h - (h - top) * 0.92f * lv
                    val amp = 2.2.dp.toPx() * slosh.value
                    val water = Path().apply {
                        moveTo(0f, h)
                        lineTo(0f, surface)
                        val steps = 12
                        for (s in 0..steps) {
                            val x = w * s / steps
                            lineTo(x, surface + amp * sin(phase + 2f * PI.toFloat() * s / steps))
                        }
                        lineTo(w, h)
                        close()
                    }
                    drawPath(water, Brush.verticalGradient(listOf(lerp(color, Color.White, 0.35f), color), startY = surface, endY = h))
                }
            }
            drawPath(glass, color.copy(alpha = 0.55f), style = Stroke(1.6.dp.toPx(), cap = StrokeCap.Round, join = StrokeJoin.Round))
            // The falling drop: a teardrop from above the rim into the glass.
            if (drop.value >= 0f) {
                val dy = -h * 0.5f + (h * 0.75f) * drop.value
                val r = w * 0.13f
                val cx = w / 2f
                val tear = Path().apply {
                    moveTo(cx, dy - r * 2.2f)
                    cubicTo(cx + r * 0.4f, dy - r, cx + r, dy - r * 0.2f, cx + r, dy + r * 0.3f)
                    cubicTo(cx + r, dy + r * 1.1f, cx - r, dy + r * 1.1f, cx - r, dy + r * 0.3f)
                    cubicTo(cx - r, dy - r * 0.2f, cx - r * 0.4f, dy - r, cx, dy - r * 2.2f)
                    close()
                }
                drawPath(tear, color)
                drawCircle(Color.White.copy(alpha = 0.7f), r * 0.28f, Offset(cx - r * 0.35f, dy + r * 0.1f))
            }
        }
        if (xp.value >= 0f) {
            Text(
                xpLabel,
                color = color,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = FontWeight.Black,
                maxLines = 1,
                softWrap = false,
                // Unbounded: the label floats wider than the glass without pushing its neighbours.
                modifier = Modifier.wrapContentSize(unbounded = true).graphicsLayer {
                    translationY = -(20.dp.toPx() + 30.dp.toPx() * xp.value)
                    alpha = if (xp.value < 0.7f) 1f else 1f - (xp.value - 0.7f) / 0.3f
                    val s = 0.7f + 0.3f * minOf(1f, xp.value * 4f)
                    scaleX = s; scaleY = s
                },
            )
        }
    }
}
