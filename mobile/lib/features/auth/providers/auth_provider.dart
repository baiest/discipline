import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:discipline/core/api/api_client.dart';
import 'package:discipline/core/api/api_exception.dart';
import 'package:discipline/core/storage/token_storage.dart';
import 'package:discipline/features/auth/domain/auth_token.dart';
import 'package:discipline/features/auth/domain/auth_user.dart';

final apiClientProvider = Provider<ApiClient>((ref) => ApiClient());
final tokenStorageProvider = Provider<TokenStorage>((ref) => TokenStorage());

enum AuthStatus { unknown, authenticated, unauthenticated }

class AuthState {
  final AuthStatus status;
  final AuthUser? user;
  final bool isLoading;
  final String? error;

  const AuthState({
    this.status = AuthStatus.unknown,
    this.user,
    this.isLoading = false,
    this.error,
  });

  AuthState copyWith({
    AuthStatus? status,
    AuthUser? user,
    bool? isLoading,
    String? error,
  }) {
    return AuthState(
      status: status ?? this.status,
      user: user ?? this.user,
      isLoading: isLoading ?? this.isLoading,
      error: error,
    );
  }
}

final authProvider = NotifierProvider<AuthNotifier, AuthState>(
  AuthNotifier.new,
);

class AuthNotifier extends Notifier<AuthState> {
  @override
  AuthState build() {
    debugPrint('[Auth] build() called — starting session check');
    _checkSession();
    Future.delayed(const Duration(seconds: 15), () {
      debugPrint('[Auth] 15s safety net fired — status=${state.status}');
      if (state.status == AuthStatus.unknown) {
        debugPrint('[Auth] still unknown after 15s, forcing unauthenticated');
        state = const AuthState(status: AuthStatus.unauthenticated);
      }
    });
    return const AuthState();
  }

  ApiClient get _api => ref.read(apiClientProvider);
  TokenStorage get _storage => ref.read(tokenStorageProvider);

  Future<void> _checkSession() async {
    debugPrint('[Auth] _checkSession() start');
    try {
      debugPrint('[Auth] checking hasTokens...');
      final hasTokens = await _storage.hasTokens
          .timeout(const Duration(seconds: 5));
      debugPrint('[Auth] hasTokens=$hasTokens');
      if (!hasTokens) {
        state = state.copyWith(status: AuthStatus.unauthenticated);
        debugPrint('[Auth] no tokens → unauthenticated');
        return;
      }
      debugPrint('[Auth] calling getProfile()...');
      final result = await _api
          .getProfile()
          .timeout(const Duration(seconds: 10));
      debugPrint('[Auth] getProfile() success');
      final user = AuthUser.fromJson(result['data'] as Map<String, dynamic>);
      state = state.copyWith(status: AuthStatus.authenticated, user: user);
      debugPrint('[Auth] authenticated as ${user.email}');
    } catch (e) {
      debugPrint('[Auth] _checkSession() caught: $e');
      state = state.copyWith(status: AuthStatus.unauthenticated);
      try { await _storage.clear(); } catch (_) {}
    }
    debugPrint('[Auth] _checkSession() done — status=${state.status}');
  }

  Future<void> login({
    required String email,
    required String password,
  }) async {
    state = state.copyWith(isLoading: true, error: null);
    try {
      final result = await _api.login(email: email, password: password);
      final token = AuthToken.fromJson(result['data'] as Map<String, dynamic>);
      await _storage.saveTokens(
        accessToken: token.accessToken,
        refreshToken: token.refreshToken,
        expiresIn: token.expiresIn,
      );
      final profile = await _api.getProfile();
      final user = AuthUser.fromJson(profile['data'] as Map<String, dynamic>);
      state = state.copyWith(
        status: AuthStatus.authenticated,
        user: user,
        isLoading: false,
      );
    } on ApiException catch (e) {
      state = state.copyWith(isLoading: false, error: e.message);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: 'Connection error');
    }
  }

  Future<void> register({
    required String email,
    required String password,
    required String firstName,
    required String lastName,
  }) async {
    state = state.copyWith(isLoading: true, error: null);
    try {
      await _api.register(
        email: email,
        password: password,
        firstName: firstName,
        lastName: lastName,
      );
      // After registration, log in automatically
      await login(email: email, password: password);
    } on ApiException catch (e) {
      state = state.copyWith(isLoading: false, error: e.message);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: 'Connection error');
    }
  }

  Future<void> registerWithTelegram({
    required String telegramToken,
    required String email,
    required String password,
    required String firstName,
    required String lastName,
  }) async {
    state = state.copyWith(isLoading: true, error: null);
    try {
      final result = await _api.registerWithTelegram(
        telegramToken: telegramToken,
        email: email,
        password: password,
        firstName: firstName,
        lastName: lastName,
      );
      final token = AuthToken.fromJson(result['data'] as Map<String, dynamic>);
      await _storage.saveTokens(
        accessToken: token.accessToken,
        refreshToken: token.refreshToken,
        expiresIn: token.expiresIn,
      );
      final profile = await _api.getProfile();
      final user = AuthUser.fromJson(profile['data'] as Map<String, dynamic>);
      state = state.copyWith(
        status: AuthStatus.authenticated,
        user: user,
        isLoading: false,
      );
    } on ApiException catch (e) {
      state = state.copyWith(isLoading: false, error: e.message);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: 'Connection error');
    }
  }

  Future<void> logout() async {
    await _storage.clear();
    state = const AuthState(status: AuthStatus.unauthenticated);
  }
}
