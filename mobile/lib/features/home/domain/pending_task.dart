class PendingTask {
  final int id;
  final String title;
  final int points;
  final DateTime? dueAt;
  final String? recurrence;
  final bool isOverdue;

  PendingTask({
    required this.id,
    required this.title,
    required this.points,
    this.dueAt,
    this.recurrence,
    this.isOverdue = false,
  });
}
