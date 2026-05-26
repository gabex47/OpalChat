import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';

import '../../auth/state/auth_controller.dart';
import '../models/user_profile.dart';
import '../repository/profile_repository.dart';

final profileControllerProvider =
    AsyncNotifierProvider<ProfileController, UserProfile?>(
  ProfileController.new,
);

class ProfileController extends AsyncNotifier<UserProfile?> {
  @override
  Future<UserProfile?> build() async {
    return ref.watch(authControllerProvider).valueOrNull?.session?.user;
  }

  Future<void> updateProfile({
    String? displayName,
    String? bio,
    String? avatarUrl,
  }) async {
    final previous = state.valueOrNull;
    state = const AsyncLoading();
    state = await AsyncValue.guard(() async {
      final user = await ref.read(profileRepositoryProvider).updateProfile(
            displayName: displayName,
            bio: bio,
            avatarUrl: avatarUrl,
          );
      await ref.read(authControllerProvider.notifier).replaceUser(user);
      return user;
    });
    if (state.hasError && previous != null) {
      state = AsyncData(previous);
    }
  }

  Future<void> pickAvatar() async {
    final file = await ImagePicker().pickImage(
      source: ImageSource.gallery,
      imageQuality: 86,
      maxWidth: 1200,
    );
    if (file == null) {
      return;
    }

    final avatarUrl = await ref.read(profileRepositoryProvider).uploadAvatar(file);
    if (avatarUrl.isEmpty) {
      return;
    }

    await updateProfile(avatarUrl: avatarUrl);
  }
}
