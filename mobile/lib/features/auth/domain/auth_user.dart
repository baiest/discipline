class AuthUser {
  final int id;
  final String email;
  final String firstName;
  final String lastName;
  final int? telegramId;
  final String role;
  final String plan;
  final bool isActive;

  AuthUser({
    required this.id,
    required this.email,
    required this.firstName,
    required this.lastName,
    this.telegramId,
    required this.role,
    required this.plan,
    required this.isActive,
  });

  factory AuthUser.fromJson(Map<String, dynamic> json) {
    return AuthUser(
      id: json['id'] as int,
      email: json['email'] as String,
      firstName: json['first_name'] as String? ?? '',
      lastName: json['last_name'] as String? ?? '',
      telegramId: json['telegram_id'] as int?,
      role: json['role'] as String? ?? 'user',
      plan: json['plan'] as String? ?? 'free',
      isActive: json['is_active'] as bool? ?? true,
    );
  }
}
