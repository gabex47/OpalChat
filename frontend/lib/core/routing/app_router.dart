import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../features/auth/presentation/login_page.dart';
import '../../features/auth/presentation/register_page.dart';
import '../../features/auth/presentation/splash_page.dart';
import '../../features/auth/presentation/username_page.dart';
import '../../features/auth/state/auth_controller.dart';
import '../../features/chat/presentation/chat_page.dart';
import '../../features/chat/presentation/home_page.dart';
import '../../features/profile/presentation/profile_page.dart';

final routerProvider = Provider<GoRouter>((ref) {
  final auth = ref.watch(authControllerProvider);

  return GoRouter(
    initialLocation: '/splash',
    redirect: (context, state) {
      final location = state.matchedLocation;
      final value = auth.valueOrNull;
      final loading = auth.isLoading && value == null;

      if (loading) {
        return location == '/splash' ? null : '/splash';
      }

      final loggedIn = value?.isAuthenticated ?? false;
      final pending = value?.hasPendingRegistration ?? false;
      final publicRoutes = {
        '/splash',
        '/login',
        '/register',
        '/username',
      };

      if (pending && location != '/username') {
        return '/username';
      }
      if (!loggedIn && !pending && !publicRoutes.contains(location)) {
        return '/login';
      }
      if (!loggedIn && !pending && location == '/splash') {
        return '/login';
      }
      if (loggedIn &&
          (location == '/splash' ||
              location == '/login' ||
              location == '/register' ||
              location == '/username')) {
        return '/';
      }

      return null;
    },
    routes: [
      GoRoute(
        path: '/splash',
        builder: (context, state) => const SplashPage(),
      ),
      GoRoute(
        path: '/login',
        builder: (context, state) => const LoginPage(),
      ),
      GoRoute(
        path: '/register',
        builder: (context, state) => const RegisterPage(),
      ),
      GoRoute(
        path: '/username',
        builder: (context, state) => const UsernamePage(),
      ),
      GoRoute(
        path: '/',
        pageBuilder: (context, state) => const NoTransitionPage(
          child: HomePage(),
        ),
      ),
      GoRoute(
        path: '/chat/:id',
        builder: (context, state) {
          return ChatPage(conversationId: state.pathParameters['id']!);
        },
      ),
      GoRoute(
        path: '/profile',
        builder: (context, state) => const ProfilePage(),
      ),
    ],
  );
});
