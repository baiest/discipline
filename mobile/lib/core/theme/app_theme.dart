import 'package:flutter/material.dart';
import 'package:discipline/core/theme/app_colors.dart';
import 'package:discipline/core/theme/app_typography.dart';

class AppTheme {
  static ThemeData get lightTheme {
    return ThemeData(
      useMaterial3: true,
      brightness: Brightness.light,
      colorScheme: ColorScheme.light(
        primary: AppColors.primary,
        primaryContainer: AppColors.cardLight,
        secondary: AppColors.info,
        surface: AppColors.surfaceLight,
        error: AppColors.error,
      ),
      scaffoldBackgroundColor: AppColors.surfaceLight,
      cardTheme: CardThemeData(
        color: AppColors.cardLight,
        elevation: 0,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
        ),
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: AppColors.surfaceLight,
        foregroundColor: AppColors.textDark,
        elevation: 0,
        centerTitle: true,
      ),
      textTheme: TextTheme(
        displayLarge: AppTypography.display.copyWith(color: AppColors.textDark),
        headlineLarge: AppTypography.headingLarge.copyWith(color: AppColors.textDark),
        headlineMedium: AppTypography.headingMedium.copyWith(color: AppColors.textDark),
        bodyLarge: AppTypography.body.copyWith(color: AppColors.textDark),
        bodyMedium: AppTypography.body.copyWith(color: AppColors.textMedium),
        bodySmall: AppTypography.bodySmall.copyWith(color: AppColors.textLight),
        labelSmall: AppTypography.caption.copyWith(color: AppColors.textLight),
      ),
      iconTheme: const IconThemeData(color: AppColors.textDark),
      dividerTheme: const DividerThemeData(color: AppColors.dividerLight),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: AppColors.surfaceLight,
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(16)),
        ),
      ),
      floatingActionButtonTheme: FloatingActionButtonThemeData(
        backgroundColor: AppColors.primary,
        foregroundColor: Colors.white,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(12),
        ),
      ),
    );
  }

  static ThemeData get darkTheme {
    return ThemeData(
      useMaterial3: true,
      brightness: Brightness.dark,
      colorScheme: ColorScheme.dark(
        primary: AppColors.primaryLight,
        primaryContainer: AppColors.cardDark,
        secondary: AppColors.info,
        surface: AppColors.surfaceDark,
        error: AppColors.error,
      ),
      scaffoldBackgroundColor: AppColors.surfaceDark,
      cardTheme: CardThemeData(
        color: AppColors.cardDark,
        elevation: 0,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
        ),
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: AppColors.surfaceDark,
        foregroundColor: AppColors.textLightDark,
        elevation: 0,
        centerTitle: true,
      ),
      textTheme: TextTheme(
        displayLarge: AppTypography.display.copyWith(color: AppColors.textLightDark),
        headlineLarge: AppTypography.headingLarge.copyWith(color: AppColors.textLightDark),
        headlineMedium: AppTypography.headingMedium.copyWith(color: AppColors.textLightDark),
        bodyLarge: AppTypography.body.copyWith(color: AppColors.textLightDark),
        bodyMedium: AppTypography.body.copyWith(color: AppColors.textMediumDark),
        bodySmall: AppTypography.bodySmall.copyWith(color: AppColors.textLightDark2),
        labelSmall: AppTypography.caption.copyWith(color: AppColors.textLightDark2),
      ),
      iconTheme: const IconThemeData(color: AppColors.textLightDark),
      dividerTheme: const DividerThemeData(color: AppColors.dividerDark),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: AppColors.surfaceDark,
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(16)),
        ),
      ),
      floatingActionButtonTheme: FloatingActionButtonThemeData(
        backgroundColor: AppColors.primary,
        foregroundColor: Colors.white,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(12),
        ),
      ),
    );
  }
}
