import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../profile/models/user_profile.dart';
import '../models/auth_models.dart';
import '../repository/auth_repository.dart';

final authControllerProvider =
    AsyncNotifierProvider<AuthController, AuthState>(AuthController.new);

class AuthController extends AsyncNotifier<AuthState> {
  @override
  Future<AuthState> build() async {
    final session = await ref.read(authRepositoryProvider).restore();
    return AuthState(session: session);
  }

  void beginRegistration({
    required String displayName,
    required String email,
    required String password,
  }) {
    state = AsyncData(
      AuthState(
        pendingRegistration: PendingRegistration(
          displayName: displayName,
          email: email,
          password: password,
        ),
        errorMessage: null,
      ),
    );
  }

  Future<void> completeRegistration(String username) async {
    final pending = state.valueOrNull?.pendingRegistration;
    if (pending == null) {
      throw 'Registration details expired';
    }

    state = AsyncData(AuthState(pendingRegistration: pending, isBusy: true));
    try {
      final session = await ref.read(authRepositoryProvider).register(
            username: username,
            displayName: pending.displayName,
            email: pending.email,
            password: pending.password,
          );
      state = AsyncData(AuthState(session: session));
    } catch (error) {
      state = AsyncData(
        AuthState(
          pendingRegistration: pending,
          errorMessage: error.toString(),
        ),
      );
    }
  }

  Future<void> login({
    required String username,
    required String password,
  }) async {
    state = const AsyncData(AuthState(isBusy: true));
    try {
      final session = await ref.read(authRepositoryProvider).login(
            username: username,
            password: password,
          );
      state = AsyncData(AuthState(session: session));
    } catch (error) {
      state = AsyncData(AuthState(errorMessage: error.toString()));
    }
  }

  Future<void> logout() async {
    final session = state.valueOrNull?.session;
    state = AsyncData(AuthState(session: session, isBusy: true));
    await ref.read(authRepositoryProvider).logout();
    state = const AsyncData(AuthState());
  }

  Future<void> replaceUser(UserProfile user) async {
    final session = state.valueOrNull?.session;
    if (session == null) {
      return;
    }

    final nextSession = session.copyWith(user: user);
    await ref.read(authRepositoryProvider).cacheSession(nextSession);
    state = AsyncData(AuthState(session: nextSession));
  }

  void cancelRegistration() {
    state = const AsyncData(AuthState());
  }
}
