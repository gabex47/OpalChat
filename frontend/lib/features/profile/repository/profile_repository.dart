import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';

import '../../../core/network/api_client.dart';
import '../models/user_profile.dart';

final profileRepositoryProvider = Provider<ProfileRepository>((ref) {
  return ProfileRepository(dio: ref.watch(dioProvider));
});

class ProfileRepository {
  const ProfileRepository({required this.dio});

  final Dio dio;

  Future<UserProfile> updateProfile({
    String? displayName,
    String? bio,
    String? avatarUrl,
  }) async {
    try {
      final response = await dio.put<Map<String, dynamic>>(
        '/api/me',
        data: {
          if (displayName != null) 'display_name': displayName,
          if (bio != null) 'bio': bio,
          if (avatarUrl != null) 'avatar_url': avatarUrl,
        },
      );
      return UserProfile.fromJson(response.data!);
    } catch (error) {
      throw apiError(error, 'Could not update profile');
    }
  }

  Future<String> uploadAvatar(XFile file) async {
    try {
      final bytes = await file.readAsBytes();
      final form = FormData.fromMap({
        'file': MultipartFile.fromBytes(bytes, filename: file.name),
      });
      final response = await dio.post<Map<String, dynamic>>(
        '/api/media',
        data: form,
        options: Options(contentType: 'multipart/form-data'),
      );
      return response.data?['url']?.toString() ?? '';
    } catch (error) {
      throw apiError(error, 'Could not upload avatar');
    }
  }
}
