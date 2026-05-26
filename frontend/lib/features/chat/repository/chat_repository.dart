import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';

import '../../../core/network/api_client.dart';
import '../../../core/storage/local_database.dart';
import '../models/chat_models.dart';

final chatRepositoryProvider = Provider<ChatRepository>((ref) {
  return ChatRepository(
    dio: ref.watch(dioProvider),
    localDatabase: ref.watch(localDatabaseProvider),
  );
});

class ChatRepository {
  const ChatRepository({
    required this.dio,
    required this.localDatabase,
  });

  final Dio dio;
  final LocalDatabase localDatabase;

  Future<List<ChatConversation>> cachedConversations() {
    return localDatabase.conversations();
  }

  Future<List<ChatConversation>> listConversations() async {
    try {
      final response = await dio.get<Map<String, dynamic>>('/api/conversations');
      final items = (response.data?['conversations'] as List? ?? [])
          .map((item) => ChatConversation.fromJson(
                Map<String, dynamic>.from(item as Map),
              ))
          .toList();
      await localDatabase.upsertConversations(items);
      return items;
    } catch (error) {
      throw apiError(error, 'Could not load chats');
    }
  }

  Future<ChatConversation> openDM(String username) async {
    try {
      final response = await dio.post<Map<String, dynamic>>(
        '/api/conversations/dm',
        data: {'username': username},
      );
      final conversation = ChatConversation.fromJson(response.data!);
      await localDatabase.upsertConversation(conversation);
      return conversation;
    } catch (error) {
      throw apiError(error, 'Could not open DM');
    }
  }

  Future<List<ChatMessage>> cachedMessages(String conversationId) {
    return localDatabase.messages(conversationId);
  }

  Future<List<ChatMessage>> listMessages(String conversationId) async {
    try {
      final response = await dio.get<Map<String, dynamic>>(
        '/api/conversations/$conversationId/messages',
      );
      final items = (response.data?['messages'] as List? ?? [])
          .map((item) => ChatMessage.fromJson(
                Map<String, dynamic>.from(item as Map),
              ))
          .toList();
      await localDatabase.upsertMessages(items);
      return items;
    } catch (error) {
      throw apiError(error, 'Could not load messages');
    }
  }

  Future<ChatMessage> sendHTTP({
    required String conversationId,
    required String content,
    required String type,
  }) async {
    try {
      final response = await dio.post<Map<String, dynamic>>(
        '/api/conversations/$conversationId/messages',
        data: {'content': content, 'type': type},
      );
      final message = ChatMessage.fromJson(response.data!);
      await localDatabase.upsertMessage(message);
      return message;
    } catch (error) {
      throw apiError(error, 'Could not send message');
    }
  }

  Future<void> cacheMessage(ChatMessage message) {
    return localDatabase.upsertMessage(message);
  }

  Future<String> uploadImage(XFile file) async {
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
      throw apiError(error, 'Could not upload image');
    }
  }

  Future<void> markRead(String conversationId) async {
    try {
      await dio.post<void>('/api/conversations/$conversationId/read');
    } catch (_) {
      // Read receipts are best-effort on flaky mobile networks.
    }
  }
}
