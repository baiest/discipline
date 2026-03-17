import 'dart:convert';

class NotificationEvent {
  final int id;
  final String eventType;
  final Map<String, dynamic> payload;
  final DateTime createdAt;

  const NotificationEvent({
    required this.id,
    required this.eventType,
    required this.payload,
    required this.createdAt,
  });

  factory NotificationEvent.fromJson(Map<String, dynamic> json) {
    final rawPayload = json['payload'];
    Map<String, dynamic> payload;
    if (rawPayload is String) {
      payload = jsonDecode(rawPayload) as Map<String, dynamic>;
    } else if (rawPayload is Map) {
      payload = Map<String, dynamic>.from(rawPayload);
    } else {
      payload = {};
    }

    return NotificationEvent(
      id: json['id'] as int,
      eventType: json['event_type'] as String,
      payload: payload,
      createdAt: DateTime.parse(json['created_at'] as String),
    );
  }
}
