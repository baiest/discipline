package com.baiest.discipline.ui.components

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathMeasure
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.unit.dp
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.exp
import kotlin.math.sin
import kotlin.random.Random

/** 0..1 looping clock shared by the celebration drawings. */
@Composable
private fun loop(periodMs: Int, label: String): State<Float> =
    rememberInfiniteTransition(label = label).animateFloat(0f, 1f, infiniteRepeatable(tween(periodMs, easing = LinearEasing)), label = label)

/** Lub-dub: two quick bumps at the start of each beat, 0 the rest of the time. */
fun heartbeat(t: Float): Float {
    fun bump(c: Float, w: Float) = exp(-((t - c) * (t - c)) / (2 * w * w))
    return bump(0.08f, 0.04f) + 0.6f * bump(0.28f, 0.045f)
}

/** Heart-rate clock for the exercise celebration (one beat per period). */
@Composable
fun rememberHeartbeat(): State<Float> = loop(1000, "heartbeat")

private val Confetti = Random(7).let { r ->
    List(34) {
        Particle(
            angle = (-170f + r.nextFloat() * 160f) * PI.toFloat() / 180f,
            speed = 0.55f + r.nextFloat() * 0.6f,
            size = 5f + r.nextFloat() * 5f,
            spin = (r.nextFloat() - 0.5f) * 900f,
            colorIndex = r.nextInt(4),
            ratio = 0.45f + r.nextFloat() * 0.5f,
        )
    }
}

private class Particle(val angle: Float, val speed: Float, val size: Float, val spin: Float, val colorIndex: Int, val ratio: Float)

/** One burst of confetti from the center that arcs out and falls, played once when shown. */
@Composable
fun ConfettiBurst(colors: List<Color>, modifier: Modifier = Modifier) {
    val t = remember { Animatable(0f) }
    LaunchedEffect(Unit) { t.animateTo(1f, tween(1900, easing = LinearEasing)) }
    Canvas(modifier) {
        val k = t.value
        if (k >= 1f) return@Canvas
        val reach = size.minDimension * 0.75f
        val c = center
        Confetti.forEach { p ->
            val d = reach * p.speed * (1f - (1f - k) * (1f - k)) // fast out, slowing down
            val fall = reach * 0.55f * k * k // gravity takes over
            val pos = Offset(c.x + cos(p.angle) * d, c.y + sin(p.angle) * d + fall)
            val alpha = if (k < 0.7f) 1f else 1f - (k - 0.7f) / 0.3f
            val w = p.size.dp.toPx()
            rotate(p.spin * k, pos) {
                drawRect(
                    colors[p.colorIndex % colors.size].copy(alpha = alpha),
                    topLeft = Offset(pos.x - w / 2, pos.y - w * p.ratio / 2),
                    size = Size(w, w * p.ratio),
                )
            }
        }
    }
}

/** Exercise: a heart that pulses on each beat over a heart-rate line sweeping across. */
@Composable
fun HeartRate(color: Color, modifier: Modifier = Modifier) {
    val beat by rememberHeartbeat()
    val sweep by loop(1000, "ecgSweep")
    Canvas(modifier) {
        val w = size.width
        val h = size.height
        // Heart in the upper half.
        val hs = 1f + 0.18f * heartbeat(beat)
        scale(hs, hs, pivot = Offset(w / 2, h * 0.3f)) { drawPath(heart(Offset(w / 2, h * 0.3f), h * 0.2f), color) }
        // Heart-rate trace in the lower half: faint full line, bright moving segment with a dot.
        val pts = listOf(0f to 0f, .3f to 0f, .36f to -.15f, .42f to 0f, .47f to 0f, .52f to -.7f, .57f to .45f, .62f to 0f, .7f to 0f, .76f to -.2f, .84f to 0f, 1f to 0f)
        val base = h * 0.74f
        val amp = h * 0.22f
        val ecg = Path().apply {
            pts.forEachIndexed { i, (x, y) -> if (i == 0) moveTo(x * w, base + y * amp) else lineTo(x * w, base + y * amp) }
        }
        val stroke = Stroke(3.dp.toPx(), cap = StrokeCap.Round, join = StrokeJoin.Round)
        drawPath(ecg, color.copy(alpha = 0.18f), style = stroke)
        val measure = PathMeasure().apply { setPath(ecg, false) }
        val len = measure.length
        val head = len * sweep
        val seg = Path()
        measure.getSegment((head - len * 0.4f).coerceAtLeast(0f), head, seg, true)
        drawPath(seg, color, style = stroke)
        drawCircle(color, 4.5.dp.toPx(), measure.getPosition(head))
    }
}

private fun heart(c: Offset, r: Float) = Path().apply {
    moveTo(c.x, c.y + r * 0.95f)
    cubicTo(c.x - r * 1.6f, c.y - r * 0.1f, c.x - r * 0.9f, c.y - r * 1.25f, c.x, c.y - r * 0.45f)
    cubicTo(c.x + r * 0.9f, c.y - r * 1.25f, c.x + r * 1.6f, c.y - r * 0.1f, c.x, c.y + r * 0.95f)
    close()
}

/** Reading: an open book whose pages keep turning, with little stars rising off it. */
@Composable
fun TurningBook(color: Color, paper: Color, modifier: Modifier = Modifier) {
    val turn by loop(1100, "pageTurn")
    val drift by loop(2400, "stars")
    Canvas(modifier) {
        val w = size.width
        val h = size.height
        val cx = w / 2
        val top = h * 0.42f
        val bottom = h * 0.92f
        val half = w * 0.36f
        val stroke = Stroke(2.5.dp.toPx(), join = StrokeJoin.Round)
        fun page(side: Float) = Path().apply {
            moveTo(cx, top + 8.dp.toPx())
            quadraticTo(cx + side * half * 0.5f, top - 6.dp.toPx(), cx + side * half, top)
            lineTo(cx + side * half, bottom - 6.dp.toPx())
            quadraticTo(cx + side * half * 0.5f, bottom - 12.dp.toPx(), cx, bottom)
            close()
        }
        val cover = Path().apply {
            moveTo(cx - half - 5.dp.toPx(), top + 4.dp.toPx())
            lineTo(cx - half - 5.dp.toPx(), bottom)
            quadraticTo(cx - half * 0.5f, bottom - 4.dp.toPx(), cx, bottom + 5.dp.toPx())
            quadraticTo(cx + half * 0.5f, bottom - 4.dp.toPx(), cx + half + 5.dp.toPx(), bottom)
            lineTo(cx + half + 5.dp.toPx(), top + 4.dp.toPx())
        }
        drawPath(cover, color, style = Stroke(6.dp.toPx(), cap = StrokeCap.Round, join = StrokeJoin.Round))
        listOf(-1f, 1f).forEach { side ->
            drawPath(page(side), paper)
            drawPath(page(side), color, style = stroke)
            lines(cx, side, half, top, bottom, color)
        }
        // The turning page: the right page folds over the spine to the left (first 70% of the loop).
        val k = (turn / 0.7f).coerceAtMost(1f)
        if (k < 1f) {
            val sx = cos(PI.toFloat() * k)
            withTransform({ scale(sx, 1f, pivot = Offset(cx, h / 2)) }) {
                drawPath(page(1f), if (sx >= 0f) paper else lerpPaper(paper, color))
                drawPath(page(1f), color, style = stroke)
                if (sx >= 0f) lines(cx, 1f, half, top, bottom, color)
            }
        }
        drawLine(color, Offset(cx, top + 8.dp.toPx()), Offset(cx, bottom), 2.5.dp.toPx())
        // Stars drifting up from the pages.
        listOf(0.3f to 0f, 0.55f to 0.33f, 0.72f to 0.66f, 0.42f to 0.5f).forEach { (fx, off) ->
            val p = (drift + off) % 1f
            val pos = Offset(w * fx + sin(p * 6f + off * 9f) * 6.dp.toPx(), top - p * h * 0.42f)
            star(pos, (3f + 4f * sin(PI.toFloat() * p)).dp.toPx(), color.copy(alpha = 1f - p))
        }
    }
}

private fun lerpPaper(paper: Color, ink: Color) = androidx.compose.ui.graphics.lerp(paper, ink, 0.12f)

private fun DrawScope.lines(cx: Float, side: Float, half: Float, top: Float, bottom: Float, color: Color) {
    val gap = (bottom - top) / 6f
    for (i in 1..4) {
        val y = top + gap * i + 2.dp.toPx()
        val inner = cx + side * half * 0.18f
        val outer = cx + side * half * (if (i == 4) 0.6f else 0.82f)
        drawLine(color.copy(alpha = 0.35f), Offset(inner, y), Offset(outer, y), 2.dp.toPx(), cap = StrokeCap.Round)
    }
}

private fun DrawScope.star(c: Offset, r: Float, color: Color) {
    val path = Path().apply {
        moveTo(c.x, c.y - r)
        quadraticTo(c.x, c.y, c.x + r, c.y)
        quadraticTo(c.x, c.y, c.x, c.y + r)
        quadraticTo(c.x, c.y, c.x - r, c.y)
        quadraticTo(c.x, c.y, c.x, c.y - r)
        close()
    }
    drawPath(path, color)
}
