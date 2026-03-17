class ApiException implements Exception {
  final int statusCode;
  final String code;
  final String message;

  ApiException({
    required this.statusCode,
    required this.code,
    required this.message,
  });

  @override
  String toString() => 'ApiException($statusCode, $code): $message';

  bool get isUnauthorized => statusCode == 401;
  bool get isConflict => statusCode == 409;
}
