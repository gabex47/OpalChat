import '../../profile/models/user_profile.dart';

class AuthSession {
  const AuthSession({
    required this.token,
    required this.user,
  });

  final String token;
  final UserProfile user;

  factory AuthSession.fromJson(Map<String, dynamic> json) {
    return AuthSession(
      token: json['token']?.toString() ?? '',
      user: UserProfile.fromJson(json['user'] as Map<String, dynamic>),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'token': token,
      'user': user.toJson(),
    };
  }

  AuthSession copyWith({
    String? token,
    UserProfile? user,
  }) {
    return AuthSession(
      token: token ?? this.token,
      user: user ?? this.user,
    );
  }
}

class PendingRegistration {
  const PendingRegistration({
    required this.displayName,
    required this.email,
    required this.password,
  });

  final String displayName;
  final String email;
  final String password;
}

class AuthState {
  const AuthState({
    this.session,
    this.pendingRegistration,
    this.isBusy = false,
    this.errorMessage,
  });

  final AuthSession? session;
  final PendingRegistration? pendingRegistration;
  final bool isBusy;
  final String? errorMessage;

  bool get isAuthenticated => session != null;
  bool get hasPendingRegistration =>
      session == null && pendingRegistration != null;

  AuthState copyWith({
    AuthSession? session,
    PendingRegistration? pendingRegistration,
    bool clearPendingRegistration = false,
    bool? isBusy,
    String? errorMessage,
  }) {
    return AuthState(
      session: session ?? this.session,
      pendingRegistration: clearPendingRegistration
          ? null
          : pendingRegistration ?? this.pendingRegistration,
      isBusy: isBusy ?? this.isBusy,
      errorMessage: errorMessage,
    );
  }
}
