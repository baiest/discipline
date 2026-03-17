import 'package:flutter/material.dart';
import 'package:discipline/core/theme/app_typography.dart';

class MotivationCard extends StatelessWidget {
  final String title;
  final String description;
  final VoidCallback? onStartNow;

  const MotivationCard({
    super.key,
    required this.title,
    required this.description,
    this.onStartNow,
  });

  @override
  Widget build(BuildContext context) {
    return Card(
      color: Theme.of(context).colorScheme.primary,
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              title,
              style: AppTypography.headingLarge.copyWith(
                color: Colors.white,
              ),
            ),
            const SizedBox(height: 8),
            Text(
              description,
              style: AppTypography.body.copyWith(
                color: Colors.white70,
              ),
            ),
            const SizedBox(height: 16),
            OutlinedButton(
              onPressed: onStartNow,
              style: OutlinedButton.styleFrom(
                side: const BorderSide(color: Colors.white),
                foregroundColor: Colors.white,
              ),
              child: const Text('Start Now'),
            ),
          ],
        ),
      ),
    );
  }
}
