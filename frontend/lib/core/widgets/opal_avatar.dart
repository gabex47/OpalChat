import 'package:flutter/material.dart';

import '../../core/network/backend_config.dart';
import '../../features/profile/models/user_profile.dart';

class OpalAvatar extends StatelessWidget {
  const OpalAvatar({
    required this.user,
    this.radius = 22,
    super.key,
  });

  final UserProfile user;
  final double radius;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final imageUrl = user.avatarUrl.trim();

    return CircleAvatar(
      radius: radius,
      backgroundColor: theme.colorScheme.primaryContainer,
      foregroundColor: theme.colorScheme.onPrimaryContainer,
      backgroundImage:
          imageUrl.isEmpty ? null : NetworkImage(BackendConfig.absoluteUrl(imageUrl)),
      child: imageUrl.isEmpty
          ? Text(
              _initials(user),
              style: TextStyle(
                fontWeight: FontWeight.w800,
                fontSize: radius * 0.55,
              ),
            )
          : null,
    );
  }

  String _initials(UserProfile user) {
    final name = user.displayName.trim().isEmpty ? user.username : user.displayName;
    if (name.trim().isEmpty) {
      return '?';
    }
    final parts = name.trim().split(RegExp(r'\s+'));
    if (parts.length == 1) {
      return parts.first.substring(0, 1).toUpperCase();
    }
    return '${parts.first.substring(0, 1)}${parts.last.substring(0, 1)}'
        .toUpperCase();
  }
}
