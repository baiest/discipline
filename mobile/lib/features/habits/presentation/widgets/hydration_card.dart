import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/features/habits/providers/hydration_provider.dart';
import 'package:discipline/shared/widgets/habit_card.dart';

class HydrationCard extends ConsumerWidget {
  const HydrationCard({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final hydrationAsync = ref.watch(hydrationProvider);

    return hydrationAsync.when(
      loading: () => const HabitCard(
        icon: Icons.water_drop_outlined,
        title: 'Hydration',
        subtitle: 'Loading...',
        actionWidget: SizedBox(
          width: 20,
          height: 20,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      ),
      error: (e, _) => HabitCard(
        icon: Icons.water_drop_outlined,
        title: 'Hydration',
        subtitle: 'Error loading',
        actionWidget: IconButton(
          icon: const Icon(Icons.refresh),
          onPressed: () => ref.invalidate(hydrationProvider),
        ),
      ),
      data: (hydration) {
        final remaining = hydration.goalGlasses - hydration.currentGlasses;
        final subtitle = hydration.isCompleted
            ? '${hydration.goalGlasses}/${hydration.goalGlasses} glasses — goal reached!'
            : '${hydration.currentGlasses}/${hydration.goalGlasses} glasses · $remaining more to go';
        return HabitCard(
          icon: Icons.water_drop_outlined,
          title: 'Hydration',
          subtitle: subtitle,
          isCompleted: hydration.isCompleted,
          actionWidget: ElevatedButton(
            onPressed: hydration.isCompleted
                ? null
                : () => ref.read(hydrationProvider.notifier).addGlass(),
            child: const Text('+1'),
          ),
        );
      },
    );
  }
}
