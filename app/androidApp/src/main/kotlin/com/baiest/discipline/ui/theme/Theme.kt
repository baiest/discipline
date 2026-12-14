package com.baiest.discipline.ui.theme

import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Density
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** One set of "Discipline Quest" colours (Stitch design system); [DarkPalette] is the original. */
data class QuestPalette(
    val night: Color, val surface: Color, val surfaceHigh: Color, val outline: Color,
    val text: Color, val textMuted: Color,
    val xp: Color, val xpLight: Color,
    val success: Color, val successBg: Color, val streak: Color, val streakBg: Color, val rescue: Color, val rescueBg: Color,
    val water: Color, val exercise: Color, val reading: Color, val pomodoro: Color,
    val isDark: Boolean,
)

val DarkPalette = QuestPalette(
    night = Color(0xFF12101A), surface = Color(0xFF1C1A26), surfaceHigh = Color(0xFF262333), outline = Color(0xFF3A3650),
    text = Color(0xFFF5F3FF), textMuted = Color(0xFFA8A3BD),
    xp = Color(0xFF7C4DFF), xpLight = Color(0xFFB6A0FF),
    success = Color(0xFF22C55E), successBg = Color(0xFF0E2A1C), streak = Color(0xFFFF8A00), streakBg = Color(0xFF3A2614),
    rescue = Color(0xFFFF5A7A), rescueBg = Color(0xFF3A0F24),
    water = Color(0xFF22D3EE), exercise = Color(0xFFA3E635), reading = Color(0xFFF472B6), pomodoro = Color(0xFFFF5A5F),
    isDark = true,
)

/**
 * Light version: soft lavender background, white cards, and the same accents darkened enough to read on
 * white. "night" stays the page background, so text placed on accent buttons (which uses night) is light.
 */
val LightPalette = QuestPalette(
    night = Color(0xFFF5F3FB), surface = Color(0xFFFFFFFF), surfaceHigh = Color(0xFFEDEAF6), outline = Color(0xFFDCD7EA),
    text = Color(0xFF1B1830), textMuted = Color(0xFF6B6585),
    xp = Color(0xFF6D3CF5), xpLight = Color(0xFF5A32D6),
    success = Color(0xFF15803D), successBg = Color(0xFFDCFCE7), streak = Color(0xFFC2410C), streakBg = Color(0xFFFFEDD5),
    rescue = Color(0xFFE11D48), rescueBg = Color(0xFFFFE4EA),
    water = Color(0xFF0E7490), exercise = Color(0xFF4D7C0F), reading = Color(0xFFBE185D), pomodoro = Color(0xFFDC2626),
    isDark = false,
)

/**
 * The active palette. Colours are read through getters backed by snapshot state, so every screen
 * recomposes when the theme switches, and non-Compose code can still read them.
 */
object Quest {
    var palette by mutableStateOf(DarkPalette)
        internal set

    val Night get() = palette.night
    val Surface get() = palette.surface
    val SurfaceHigh get() = palette.surfaceHigh
    val Outline get() = palette.outline
    val Text get() = palette.text
    val TextMuted get() = palette.textMuted

    val Xp get() = palette.xp
    val XpLight get() = palette.xpLight
    val Success get() = palette.success
    val SuccessBg get() = palette.successBg
    val Streak get() = palette.streak
    val StreakBg get() = palette.streakBg
    val Rescue get() = palette.rescue
    val RescueBg get() = palette.rescueBg

    val Water get() = palette.water
    val Exercise get() = palette.exercise
    val Reading get() = palette.reading
    val Pomodoro get() = palette.pomodoro
}

private fun scheme(p: QuestPalette) = (if (p.isDark) darkColorScheme() else lightColorScheme()).copy(
    primary = p.xp,
    onPrimary = Color.White,
    primaryContainer = p.xpLight,
    onPrimaryContainer = p.night,
    secondary = p.success,
    tertiary = p.streak,
    error = p.rescue,
    background = p.night,
    onBackground = p.text,
    surface = p.night,
    onSurface = p.text,
    surfaceVariant = p.surface,
    onSurfaceVariant = p.textMuted,
    surfaceContainer = p.surface,
    surfaceContainerHigh = p.surfaceHigh,
    surfaceContainerHighest = p.surfaceHigh,
    surfaceContainerLow = p.surface,
    outline = p.outline,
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
fun QuestTheme(mode: ThemeMode = ThemeMode.SYSTEM, content: @Composable () -> Unit) {
    val dark = when (mode) {
        ThemeMode.SYSTEM -> isSystemInDarkTheme()
        ThemeMode.DARK -> true
        ThemeMode.LIGHT -> false
    }
    val palette = if (dark) DarkPalette else LightPalette
    // Set synchronously so this very composition already reads the right colours.
    if (Quest.palette != palette) Quest.palette = palette
    val density = LocalDensity.current
    val capped = Density(density.density, density.fontScale.coerceAtMost(MAX_FONT_SCALE))
    CompositionLocalProvider(LocalDensity provides capped) {
        MaterialTheme(colorScheme = remember(palette) { scheme(palette) }, typography = type, shapes = shapes, content = content)
    }
}
