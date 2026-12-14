package com.baiest.discipline.ui.theme

import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Density
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** "Discipline Quest" palette from the Stitch design system. */
object Quest {
    val Night = Color(0xFF12101A)
    val Surface = Color(0xFF1C1A26)
    val SurfaceHigh = Color(0xFF262333)
    val Outline = Color(0xFF3A3650)
    val Text = Color(0xFFF5F3FF)
    val TextMuted = Color(0xFFA8A3BD)

    val Xp = Color(0xFF7C4DFF)
    val XpLight = Color(0xFFB6A0FF)
    val Success = Color(0xFF22C55E)
    val SuccessBg = Color(0xFF0E2A1C)
    val Streak = Color(0xFFFF8A00)
    val StreakBg = Color(0xFF3A2614)
    val Rescue = Color(0xFFFF5A7A)
    val RescueBg = Color(0xFF3A0F24)

    val Water = Color(0xFF22D3EE)
    val Exercise = Color(0xFFA3E635)
    val Reading = Color(0xFFF472B6)
    val Pomodoro = Color(0xFFFF5A5F)
}

private val colors = darkColorScheme(
    primary = Quest.Xp,
    onPrimary = Color.White,
    primaryContainer = Quest.XpLight,
    onPrimaryContainer = Quest.Night,
    secondary = Quest.Success,
    tertiary = Quest.Streak,
    error = Quest.Rescue,
    background = Quest.Night,
    onBackground = Quest.Text,
    surface = Quest.Night,
    onSurface = Quest.Text,
    surfaceVariant = Quest.Surface,
    onSurfaceVariant = Quest.TextMuted,
    surfaceContainer = Quest.Surface,
    surfaceContainerHigh = Quest.SurfaceHigh,
    surfaceContainerLow = Quest.Surface,
    outline = Quest.Outline,
)

private val type = Typography(
    headlineLarge = TextStyle(fontWeight = FontWeight.ExtraBold, fontSize = 32.sp, lineHeight = 38.sp),
    headlineMedium = TextStyle(fontWeight = FontWeight.ExtraBold, fontSize = 26.sp, lineHeight = 32.sp),
    titleLarge = TextStyle(fontWeight = FontWeight.Bold, fontSize = 22.sp, lineHeight = 28.sp),
    titleMedium = TextStyle(fontWeight = FontWeight.Bold, fontSize = 17.sp, lineHeight = 22.sp),
    bodyLarge = TextStyle(fontWeight = FontWeight.Normal, fontSize = 16.sp, lineHeight = 22.sp),
    bodyMedium = TextStyle(fontWeight = FontWeight.Normal, fontSize = 14.sp, lineHeight = 20.sp),
    labelLarge = TextStyle(fontWeight = FontWeight.Bold, fontSize = 15.sp),
    labelMedium = TextStyle(fontWeight = FontWeight.Bold, fontSize = 13.sp, letterSpacing = 1.2.sp),
)

private val shapes = Shapes(
    small = RoundedCornerShape(12.dp),
    medium = RoundedCornerShape(20.dp),
    large = RoundedCornerShape(28.dp),
)

/**
 * Large system font sizes are honoured up to [MAX_FONT_SCALE]; beyond that the dense, game-like cards
 * (chips, rings, steppers) start to wrap and clip, so text stops growing there.
 */
private const val MAX_FONT_SCALE = 1.15f

@Composable
fun QuestTheme(content: @Composable () -> Unit) {
    val density = LocalDensity.current
    val capped = Density(density.density, density.fontScale.coerceAtMost(MAX_FONT_SCALE))
    CompositionLocalProvider(LocalDensity provides capped) {
        MaterialTheme(colorScheme = colors, typography = type, shapes = shapes, content = content)
    }
}
