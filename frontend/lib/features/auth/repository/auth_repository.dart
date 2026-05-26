import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/network/api_client.dart';
import '../../../core/storage/session_store.dart';
import '../models/auth_models.dart';

final authRepositoryProvider = Provider<AuthRepository>((ref) {
  return AuthRepository(
    dio: ref.watch(dioProvider),
    sessionStore: ref.watch(sessionStoreProvider),
  );
});

class AuthRepository {
  const AuthRepository({
    required this.dio,
    required this.sessionStore,
  });

  final Dio dio;
  final SessionStore sessionStore;

  Future<AuthSession?> restore() async {
    final cached = await sessionStore.load();
    if (cached == null) {
      return null;
    }

    try {
      final response = await dio.get<Map<String, dynamic>>('/api/me');
      final session = cached.copyWith(
        user: cached.user.copyWith(
          id: response.data?['id']?.toString(),
          username: response.data?['username']?.toString(),
          email: response.data?['email']?.toString(),
          displayName: response.data?['display_name']?.toString(),
          avatarUrl: response.data?['avatar_url']?.toString(),
          bio: response.data?['bio']?.toString(),
          createdAt: DateTime.tryParse(
            response.data?['created_at']?.toString() ?? '',
          ),
        ),
      );
      await sessionStore.save(session);
      return session;
    } catch (_) {
      await sessionStore.clear();
      return null;
    }
  }

  Future<AuthSession> login({
    required String username,
    required String password,
  }) async {
    try {
      final response = await dio.post<Map<String, dynamic>>(
        '/api/auth/login',
        data: {'username': username, 'password': password},
      );
      final session = AuthSession.fromJson(response.data!);
      await sessionStore.save(session);
      return session;
    } catch (error) {
      throw apiError(error, 'Could not log in');
    }
  }

  Future<AuthSession> register({
    required String username,
    required String displayName,
    required String email,
    required String password,
  }) async {
    try {
      final response = await dio.post<Map<String, dynamic>>(
        '/api/auth/register',
        data: {
          'username': username,
          'display_name': displayName,
          'email': email,
          'password': password,
        },
      );
      final session = AuthSession.fromJson(response.data!);
      await sessionStore.save(session);
      return session;
    } catch (error) {
      throw apiError(error, 'Could not create account');
    }
  }

  Future<void> logout() async {
    try {
      await dio.post<void>('/api/auth/logout');
    } catch (_) {
      // Local logout should still complete if the server is unreachable.
    }
    await sessionStore.clear();
  }

  Future<void> cacheSession(AuthSession session) {
    return sessionStore.save(session);
  }
}
