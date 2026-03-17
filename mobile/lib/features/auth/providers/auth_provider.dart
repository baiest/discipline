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
    _checkSession();
    return const AuthState();
  }

  ApiClient get _api => ref.read(apiClientProvider);
  TokenStorage get _storage => ref.read(tokenStorageProvider);

  Future<void> _checkSession() async {
    final hasTokens = await _storage.hasTokens;
    if (!hasTokens) {
      state = state.copyWith(status: AuthStatus.unauthenticated);
      return;
    }
    try {
      final result = await _api.getProfile();
      final user = AuthUser.fromJson(result['data'] as Map<String, dynamic>);
      state = state.copyWith(status: AuthStatus.authenticated, user: user);
    } catch (_) {
      await _storage.clear();
      state = state.copyWith(status: AuthStatus.unauthenticated);
    }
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
