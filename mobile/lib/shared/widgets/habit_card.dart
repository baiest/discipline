import 'package:flutter/material.dart';
import 'package:discipline/core/theme/app_typography.dart';

class HabitCard extends StatelessWidget {
  final IconData icon;
  final String title;
  final String subtitle;
  final Widget actionWidget;
  final VoidCallback? onTap;
  final bool isCompleted;

  const HabitCard({
    super.key,
    required this.icon,
    required this.title,
    required this.subtitle,
    required this.actionWidget,
    this.onTap,
    this.isCompleted = false,
  });

  @override
  Widget build(BuildContext context) {
    final iconBg = isCompleted
        ? Colors.green.shade100
        : Theme.of(context).colorScheme.primaryContainer;
    final iconColor =
        isCompleted ? Colors.green.shade700 : Theme.of(context).colorScheme.primary;

    return GestureDetector(
      onTap: onTap,
      child: Card(
        color: isCompleted ? Colors.green.shade50 : null,
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Container(
                width: 56,
                height: 56,
                decoration: BoxDecoration(
                  color: iconBg,
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Icon(
                  isCompleted ? Icons.check_circle : icon,
                  color: iconColor,
                  size: 28,
                ),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Text(
                      title,
                      style: AppTypography.headingMedium,
                    ),
                    const SizedBox(height: 4),
                    Text(
                      subtitle,
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 12),
              actionWidget,
            ],
          ),
        ),
      ),
    );
  }
}
