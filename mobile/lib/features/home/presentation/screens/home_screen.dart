import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/theme/app_typography.dart';
import 'package:discipline/features/home/providers/home_provider.dart';
import 'package:discipline/features/home/providers/tasks_provider.dart';
import 'package:discipline/features/home/domain/pending_task.dart';
import 'package:discipline/features/stats/domain/report.dart';
import 'package:discipline/shared/widgets/app_scaffold.dart';
import 'package:discipline/features/stats/presentation/widgets/stat_card.dart';

class HomeScreen extends ConsumerWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final reportAsync = ref.watch(homeStatsProvider);
    final tasksAsync = ref.watch(pendingTasksProvider);

    Future<void> onRefresh() async {
      ref.invalidate(homeStatsProvider);
      ref.invalidate(pendingTasksProvider);
      // Wait for both to complete.
      await Future.wait([
        ref.read(homeStatsProvider.future).catchError((_) => Report(
              totalPoints: 0,
              pointsToday: 0,
              streak: 0,
              completedToday: 0,
              totalToday: 0,
              hydrationPercentage: 0,
              exercisePercentage: 0,
              pomodoroPercentage: 0,
            )),
        ref
            .read(pendingTasksProvider.future)
            .catchError((_) => <PendingTask>[]),
      ]);
    }

    return AppScaffold(
      title: 'Dashboard',
      body: RefreshIndicator(
        onRefresh: onRefresh,
        child: reportAsync.when(
          loading: () => const Center(child: CircularProgressIndicator()),
          error: (error, stack) => ListView(
            children: [
              const SizedBox(height: 120),
              Center(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text('Error: $error'),
                    const SizedBox(height: 12),
                    FilledButton(
                      onPressed: () => ref.invalidate(homeStatsProvider),
                      child: const Text('Retry'),
                    ),
                  ],
                ),
              ),
            ],
          ),
          data: (report) {
            final tasks = tasksAsync.value ?? [];
            final isTasksLoading = tasksAsync.isLoading;

            return _HomeBody(
              report: report,
              tasks: tasks,
              isTasksLoading: isTasksLoading,
            );
          },
        ),
      ),
    );
  }
}

class _HomeBody extends ConsumerStatefulWidget {
  final Report report;
  final List<PendingTask> tasks;
  final bool isTasksLoading;

  const _HomeBody({
    required this.report,
    required this.tasks,
    required this.isTasksLoading,
  });

  @override
  ConsumerState<_HomeBody> createState() => _HomeBodyState();
}

class _HomeBodyState extends ConsumerState<_HomeBody> {
  GlobalKey<AnimatedListState> _listKey = GlobalKey<AnimatedListState>();
  late List<PendingTask> _tasks;
  final Set<int> _completingIds = {};

  @override
  void initState() {
    super.initState();
    _tasks = List.from(widget.tasks);
  }

  @override
  void didUpdateWidget(_HomeBody oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.tasks != oldWidget.tasks &&
        widget.tasks.length != _tasks.length) {
      setState(() {
        _tasks = List.from(widget.tasks);
        // Reset the AnimatedList so it reinitializes with the correct item
        // count. This handles the initial load where the list starts empty
        // and tasks arrive after the report resolves.
        _listKey = GlobalKey<AnimatedListState>();
      });
    }
  }

  Future<void> _onComplete(PendingTask task) async {
    final confirmed = await showDialog<bool?>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Complete task'),
        content: Text('Mark "${task.title}" as done?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Done'),
          ),
        ],
      ),
    );

    if (confirmed != true || !mounted) return;

    final index = _tasks.indexWhere((t) => t.id == task.id);
    if (index == -1) return;

    // Show green "completing" state briefly before removing.
    setState(() => _completingIds.add(task.id));
    await Future.delayed(const Duration(milliseconds: 600));
    if (!mounted) return;

    final removed = _tasks[index];
    setState(() {
      _tasks.removeAt(index);
      _completingIds.remove(task.id);
    });
    _listKey.currentState?.removeItem(
      index,
      (ctx, animation) => _TaskTile(
        task: removed,
        animation: animation,
        onDone: () {},
        isCompleting: true,
      ),
      duration: const Duration(milliseconds: 350),
    );

    await ref.read(pendingTasksProvider.notifier).complete(task.id);
    // Refresh stats so points update immediately after completing a task.
    ref.invalidate(homeStatsProvider);
  }

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;

    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Row(
          children: [
            Expanded(
              child: StatCard(
                label: 'Total Points',
                value: '${widget.report.totalPoints}',
                icon: Icons.star,
                iconColor: Colors.amber,
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: StatCard(
                label: 'Streak',
                value: '${widget.report.streak} days',
                icon: Icons.local_fire_department,
                iconColor: Colors.red,
              ),
            ),
          ],
        ),
        if (widget.report.pointsToday > 0) ...[
          const SizedBox(height: 8),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: Text(
              '+${widget.report.pointsToday} pts earned today',
              style: AppTypography.bodySmall.copyWith(
                color: colorScheme.primary,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
        const SizedBox(height: 24),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text('Pending Tasks', style: AppTypography.headingLarge),
            if (widget.isTasksLoading)
              const SizedBox(
                width: 16,
                height: 16,
                child: CircularProgressIndicator(strokeWidth: 2),
              )
            else
              Text(
                '${_tasks.length} left',
                style: AppTypography.bodySmall.copyWith(
                  color: colorScheme.onSurfaceVariant,
                ),
              ),
          ],
        ),
        const SizedBox(height: 12),
        if (_tasks.isEmpty && !widget.isTasksLoading)
          _EmptyTasks()
        else
          AnimatedList(
            key: _listKey,
            shrinkWrap: true,
            physics: const NeverScrollableScrollPhysics(),
            initialItemCount: _tasks.length,
            itemBuilder: (ctx, i, animation) {
              final task = _tasks[i];
              return _TaskTile(
                task: task,
                animation: animation,
                onDone: () => _onComplete(task),
                isCompleting: _completingIds.contains(task.id),
              );
            },
          ),
      ],
    );
  }
}

class _TaskTile extends StatelessWidget {
  final PendingTask task;
  final Animation<double> animation;
  final VoidCallback onDone;
  final bool isCompleting;

  const _TaskTile({
    required this.task,
    required this.animation,
    required this.onDone,
    this.isCompleting = false,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    final hour = task.dueAt?.hour.toString().padLeft(2, '0');
    final min = task.dueAt?.minute.toString().padLeft(2, '0');

    final cardColor = isCompleting
        ? Colors.green.shade50
        : task.isOverdue
            ? null
            : null;
    final borderSide = isCompleting
        ? const BorderSide(color: Colors.green, width: 1.5)
        : task.isOverdue
            ? const BorderSide(color: Colors.red, width: 1.5)
            : BorderSide.none;

    return SizeTransition(
      sizeFactor: animation,
      child: FadeTransition(
        opacity: animation,
        child: Card(
          color: cardColor,
          margin: const EdgeInsets.only(bottom: 8),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(16),
            side: borderSide,
          ),
          child: ListTile(
            contentPadding:
                const EdgeInsets.symmetric(horizontal: 16, vertical: 6),
            leading: CircleAvatar(
              backgroundColor: isCompleting
                  ? Colors.green.shade100
                  : task.isOverdue
                      ? Colors.red.shade50
                      : colorScheme.primaryContainer,
              child: isCompleting
                  ? const Icon(Icons.check, color: Colors.green, size: 20)
                  : Text(
                      '+${task.points}',
                      style: AppTypography.caption.copyWith(
                        color:
                            task.isOverdue ? Colors.red : colorScheme.primary,
                      ),
                    ),
            ),
            title: Row(
              children: [
                if (!isCompleting && task.isOverdue) const SizedBox(width: 4),
                Expanded(
                  child: Text(
                    task.title,
                    style: AppTypography.headingMedium.copyWith(
                      color: isCompleting
                          ? Colors.green.shade700
                          : task.isOverdue
                              ? Colors.red
                              : colorScheme.onSurface,
                    ),
                  ),
                ),
              ],
            ),
            subtitle: isCompleting
                ? Text(
                    'Completed!',
                    style: AppTypography.bodySmall.copyWith(
                      color: Colors.green.shade700,
                      fontWeight: FontWeight.w600,
                    ),
                  )
                : Row(
                    children: [
                      if (task.dueAt != null) ...[
                        Icon(
                          Icons.schedule,
                          size: 14,
                          color: task.isOverdue
                              ? Colors.red
                              : colorScheme.onSurfaceVariant,
                        ),
                        const SizedBox(width: 4),
                        Text(
                          '$hour:$min',
                          style: AppTypography.bodySmall.copyWith(
                            color: task.isOverdue
                                ? Colors.red
                                : colorScheme.onSurfaceVariant,
                          ),
                        ),
                        const SizedBox(width: 8),
                      ],
                      if (task.recurrence != null)
                        Container(
                          padding: const EdgeInsets.symmetric(
                              horizontal: 6, vertical: 2),
                          decoration: BoxDecoration(
                            color: colorScheme.primaryContainer,
                            borderRadius: BorderRadius.circular(4),
                          ),
                          child: Text(
                            task.recurrence!,
                            style: AppTypography.caption.copyWith(
                              color: colorScheme.primary,
                            ),
                          ),
                        ),
                    ],
                  ),
            trailing: isCompleting
                ? const Icon(Icons.check_circle, color: Colors.green, size: 28)
                : IconButton(
                    icon: const Icon(Icons.check_circle_outline),
                    color: Colors.green,
                    iconSize: 28,
                    onPressed: onDone,
                  ),
          ),
        ),
      ),
    );
  }
}

class _EmptyTasks extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 40),
      child: Column(
        children: [
          Icon(Icons.check_circle, size: 56, color: Colors.green.shade300),
          const SizedBox(height: 16),
          Text(
            'All done for today!',
            style: AppTypography.headingMedium.copyWith(
              color: Theme.of(context).colorScheme.onSurface,
            ),
          ),
          const SizedBox(height: 6),
          Text(
            'No pending tasks',
            style: AppTypography.body.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}
