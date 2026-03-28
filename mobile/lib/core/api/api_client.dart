import 'dart:convert';
import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import 'package:discipline/core/api/api_config.dart';
import 'package:discipline/core/api/api_exception.dart';
import 'package:discipline/core/storage/token_storage.dart';

class ApiClient {
  final TokenStorage _tokenStorage;
  final http.Client _http;

  ApiClient({TokenStorage? tokenStorage, http.Client? httpClient})
      : _tokenStorage = tokenStorage ?? TokenStorage(),
        _http = httpClient ?? http.Client();

  // --- Auth endpoints (no token needed) ---

  Future<Map<String, dynamic>> register({
    required String email,
    required String password,
    required String firstName,
    required String lastName,
  }) async {
    return _post('${ApiConfig.authBaseUrl}/auth/register', body: {
      'email': email,
      'password': password,
      'first_name': firstName,
      'last_name': lastName,
    });
  }

  Future<Map<String, dynamic>> registerWithTelegram({
    required String telegramToken,
    required String email,
    required String password,
    required String firstName,
    required String lastName,
  }) async {
    return _post('${ApiConfig.authBaseUrl}/auth/register-telegram', body: {
      'telegram_token': telegramToken,
      'email': email,
      'password': password,
      'first_name': firstName,
      'last_name': lastName,
    });
  }

  Future<Map<String, dynamic>> login({
    required String email,
    required String password,
  }) async {
    return _post('${ApiConfig.authBaseUrl}/auth/login', body: {
      'email': email,
      'password': password,
    });
  }

  Future<Map<String, dynamic>> refreshToken(String refreshToken) async {
    return _post('${ApiConfig.authBaseUrl}/auth/refresh', body: {
      'refresh_token': refreshToken,
    });
  }

  Future<Map<String, dynamic>> getProfile() async {
    return _authGet('${ApiConfig.authBaseUrl}/auth/me');
  }

  // --- Task API endpoints (token required) ---

  Future<Map<String, dynamic>> getTasks() async {
    return _authGet('${ApiConfig.apiBaseUrl}/tasks');
  }

  Future<Map<String, dynamic>> createTask({
    required String title,
    required int points,
    String? description,
    String? recurrence,
    DateTime? dueAt,
  }) async {
    final body = <String, dynamic>{
      'title': title,
      'points': points,
    };
    if (description != null) body['description'] = description;
    if (recurrence != null) body['recurrence'] = recurrence;
    if (dueAt != null) body['due_at'] = dueAt.toUtc().toIso8601String();
    return _authPost('${ApiConfig.apiBaseUrl}/tasks', body: body);
  }

  Future<Map<String, dynamic>> completeTask(int id) async {
    return _authPost('${ApiConfig.apiBaseUrl}/tasks/$id/complete');
  }

  Future<void> deleteTask(int id) async {
    await _authDelete('${ApiConfig.apiBaseUrl}/tasks/$id');
  }

  // --- Habits ---

  Future<Map<String, dynamic>> getHabits() async {
    return _authGet('${ApiConfig.apiBaseUrl}/habits');
  }

  Future<Map<String, dynamic>> setWaterGoal(int glassesPerDay) async {
    return _authPost('${ApiConfig.apiBaseUrl}/habits/water', body: {
      'glasses_per_day': glassesPerDay,
    });
  }

  Future<Map<String, dynamic>> setExerciseSchedule({
    required String time,
    required int duration,
  }) async {
    return _authPost('${ApiConfig.apiBaseUrl}/habits/exercise', body: {
      'time': time,
      'duration': duration,
    });
  }

  // --- Water ---

  Future<Map<String, dynamic>> drinkWater() async {
    return _authPost('${ApiConfig.apiBaseUrl}/water/drink');
  }

  Future<Map<String, dynamic>> getWaterToday() async {
    return _authGet('${ApiConfig.apiBaseUrl}/water/today');
  }

  // --- Pomodoro ---

  Future<Map<String, dynamic>> startPomodoro({int minutes = 25}) async {
    return _authPost('${ApiConfig.apiBaseUrl}/pomodoro/start', body: {
      'minutes': minutes,
    });
  }

  Future<Map<String, dynamic>> completePomodoro() async {
    return _authPost('${ApiConfig.apiBaseUrl}/pomodoro/complete');
  }

  Future<Map<String, dynamic>> getActivePomodoro() async {
    return _authGet('${ApiConfig.apiBaseUrl}/pomodoro/active');
  }

  // --- Stats ---

  Future<Map<String, dynamic>> getStatsToday() async {
    return _authGet('${ApiConfig.apiBaseUrl}/stats/today');
  }

  // --- Internal HTTP helpers ---

  Future<String?> _getValidToken() async {
    final hasTokens = await _tokenStorage.hasTokens;
    debugPrint('[ApiClient] _getValidToken() hasTokens=$hasTokens');

    if (await _tokenStorage.isTokenExpired) {
      debugPrint('[ApiClient] token expired, refreshing...');
      final refresh = await _tokenStorage.refreshToken;
      if (refresh == null) {
        debugPrint('[ApiClient] no refresh token');
        return null;
      }
      try {
        final result = await refreshToken(refresh);
        final data = result['data'] as Map<String, dynamic>;
        await _tokenStorage.saveTokens(
          accessToken: data['access_token'] as String,
          refreshToken: data['refresh_token'] as String,
          expiresIn: data['expires_in'] as int,
        );
        debugPrint('[ApiClient] token refreshed');
        return data['access_token'] as String;
      } catch (e) {
        debugPrint('[ApiClient] refresh failed: $e');
        await _tokenStorage.clear();
        return null;
      }
    }
    final token = await _tokenStorage.accessToken;
    debugPrint('[ApiClient] token=${token == null ? 'null' : 'present'}');
    return token;
  }

  Future<Map<String, dynamic>> _post(String url,
      {Map<String, dynamic>? body}) async {
    final response = await _http.post(
      Uri.parse(url),
      headers: {'Content-Type': 'application/json'},
      body: body != null ? jsonEncode(body) : null,
    );
    return _handleResponse(response);
  }

  Future<Map<String, dynamic>> _authGet(String url) async {
    final token = await _getValidToken();
    debugPrint('[ApiClient] GET $url with token=${token == null ? 'null' : 'present'}');
    final response = await _http.get(
      Uri.parse(url),
      headers: {
        'Content-Type': 'application/json',
        if (token != null) 'Authorization': 'Bearer $token',
      },
    );
    return _handleResponse(response);
  }

  Future<Map<String, dynamic>> _authPost(String url,
      {Map<String, dynamic>? body}) async {
    final token = await _getValidToken();
    debugPrint('[ApiClient] POST $url with token=${token == null ? 'null' : 'present'}');
    final response = await _http.post(
      Uri.parse(url),
      headers: {
        'Content-Type': 'application/json',
        if (token != null) 'Authorization': 'Bearer $token',
      },
      body: body != null ? jsonEncode(body) : null,
    );
    return _handleResponse(response);
  }

  Future<void> _authDelete(String url) async {
    final token = await _getValidToken();
    final response = await _http.delete(
      Uri.parse(url),
      headers: {
        'Content-Type': 'application/json',
        if (token != null) 'Authorization': 'Bearer $token',
      },
    );
    if (response.statusCode >= 400) {
      _throwApiException(response);
    }
  }

  Map<String, dynamic> _handleResponse(http.Response response) {
    final body = jsonDecode(response.body) as Map<String, dynamic>;
    if (response.statusCode >= 400) {
      final error = body['error'] as Map<String, dynamic>? ?? {};
      throw ApiException(
        statusCode: response.statusCode,
        code: error['code'] as String? ?? 'unknown',
        message: error['message'] as String? ?? 'Unknown error',
      );
    }
    return body;
  }

  Never _throwApiException(http.Response response) {
    Map<String, dynamic> body;
    try {
      body = jsonDecode(response.body) as Map<String, dynamic>;
    } catch (_) {
      throw ApiException(
        statusCode: response.statusCode,
        code: 'unknown',
        message: response.body,
      );
    }
    final error = body['error'] as Map<String, dynamic>? ?? {};
    throw ApiException(
      statusCode: response.statusCode,
      code: error['code'] as String? ?? 'unknown',
      message: error['message'] as String? ?? 'Unknown error',
    );
  }
}
