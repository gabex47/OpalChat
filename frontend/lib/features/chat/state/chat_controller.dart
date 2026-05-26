import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';

import '../../../core/network/realtime_client.dart';
import '../../auth/state/auth_controller.dart';
import '../models/chat_models.dart';
import '../repository/chat_repository.dart';

final chatControllerProvider =
    AsyncNotifierProvider<ChatController, ChatState>(ChatController.new);

class ChatState {
  const ChatState({
    this.conversations = const [],
    this.messagesByConversation = const {},
    this.activeConversationId,
  });

  final List<ChatConversation> conversations;
  final Map<String, List<ChatMessage>> messagesByConversation;
  final String? activeConversationId;

  List<ChatMessage> messagesFor(String conversationId) {
    return messagesByConversation[conversationId] ?? const [];
  }

  ChatConversation? conversation(String id) {
    for (final conversation in conversations) {
      if (conversation.id == id) {
        return conversation;
      }
    }
    return null;
  }

  ChatState copyWith({
    List<ChatConversation>? conversations,
    Map<String, List<ChatMessage>>? messagesByConversation,
    String? activeConversationId,
  }) {
    return ChatState(
      conversations: conversations ?? this.conversations,
      messagesByConversation:
          messagesByConversation ?? this.messagesByConversation,
      activeConversationId: activeConversationId ?? this.activeConversationId,
    );
  }
}

class ChatController extends AsyncNotifier<ChatState> {
  StreamSubscription<RealtimeEvent>? _realtimeSubscription;

  @override
  Future<ChatState> build() async {
    await _realtimeSubscription?.cancel();
    _realtimeSubscription = null;
    ref.onDispose(() => _realtimeSubscription?.cancel());

    final session = ref.watch(authControllerProvider).valueOrNull?.session;
    final realtime = ref.read(realtimeClientProvider);
    final repo = ref.read(chatRepositoryProvider);

    if (session == null) {
      realtime.disconnect();
      return const ChatState();
    }

    realtime.connect(session.token);
    _realtimeSubscription = realtime.events.listen(_handleRealtimeEvent);

    final cached = await repo.cachedConversations();
    try {
      final remote = await repo.listConversations();
      return ChatState(conversations: remote);
    } catch (_) {
      return ChatState(conversations: cached);
    }
  }

  Future<void> refreshConversations() async {
    final current = state.valueOrNull ?? const ChatState();
    state = AsyncData(current);
    final conversations = await ref.read(chatRepositoryProvider).listConversations();
    state = AsyncData(current.copyWith(conversations: conversations));
  }

  Future<ChatConversation> openDM(String username) async {
    final conversation = await ref.read(chatRepositoryProvider).openDM(username);
    final current = state.valueOrNull ?? const ChatState();
    state = AsyncData(_upsertConversation(current, conversation));
    return conversation;
  }

  Future<void> loadMessages(String conversationId) async {
    final repo = ref.read(chatRepositoryProvider);
    final current = state.valueOrNull ?? const ChatState();
    final cached = await repo.cachedMessages(conversationId);
    state = AsyncData(_replaceMessages(
      current.copyWith(activeConversationId: conversationId),
      conversationId,
      cached,
    ));

    try {
      final remote = await repo.listMessages(conversationId);
      state = AsyncData(_replaceMessages(
        state.valueOrNull ?? const ChatState(),
        conversationId,
        remote,
      ));
      await markRead(conversationId);
    } catch (_) {
      await markRead(conversationId);
    }
  }

  Future<void> sendText(String conversationId, String content) {
    return _sendMessage(
      conversationId: conversationId,
      content: content,
      type: 'text',
    );
  }

  Future<void> sendImage(String conversationId) async {
    final file = await ImagePicker().pickImage(
      source: ImageSource.gallery,
      imageQuality: 86,
      maxWidth: 1800,
    );
    if (file == null) {
      return;
    }

    final url = await ref.read(chatRepositoryProvider).uploadImage(file);
    if (url.isEmpty) {
      return;
    }

    await _sendMessage(
      conversationId: conversationId,
      content: url,
      type: 'image',
    );
  }

  Future<void> markRead(String conversationId) async {
    final sent = ref.read(realtimeClientProvider).send({
      'type': 'message.read',
      'conversation_id': conversationId,
    });
    if (!sent) {
      await ref.read(chatRepositoryProvider).markRead(conversationId);
    }
  }

  Future<void> _sendMessage({
    required String conversationId,
    required String content,
    required String type,
  }) async {
    final trimmed = content.trim();
    if (trimmed.isEmpty) {
      return;
    }

    final session = ref.read(authControllerProvider).valueOrNull?.session;
    if (session == null) {
      return;
    }

    final clientId = 'local-${DateTime.now().microsecondsSinceEpoch}';
    final pending = ChatMessage(
      id: clientId,
      conversationId: conversationId,
      senderId: session.user.id,
      content: trimmed,
      type: type,
      createdAt: DateTime.now().toUtc(),
      status: 'sending',
      clientId: clientId,
    );

    await ref.read(chatRepositoryProvider).cacheMessage(pending);
    _putMessage(pending);

    final sent = ref.read(realtimeClientProvider).send({
      'type': 'message.send',
      'client_id': clientId,
      'conversation_id': conversationId,
      'content': trimmed,
      'message_type': type,
    });

    if (!sent) {
      try {
        final saved = await ref.read(chatRepositoryProvider).sendHTTP(
              conversationId: conversationId,
              content: trimmed,
              type: type,
            );
        final confirmed = saved.copyWith(clientId: clientId, status: 'sent');
        await ref.read(chatRepositoryProvider).cacheMessage(confirmed);
        _putMessage(confirmed);
      } catch (_) {
        _putMessage(pending.copyWith(status: 'failed'));
      }
    }
  }

  Future<void> _handleRealtimeEvent(RealtimeEvent event) async {
    if (event.type == 'message.created') {
      final rawMessage = event.data['message'];
      if (rawMessage is! Map) {
        return;
      }

      final message = ChatMessage.fromJson(
        Map<String, dynamic>.from(rawMessage),
      ).copyWith(
        clientId: event.data['client_id']?.toString(),
        status: 'sent',
      );

      await ref.read(chatRepositoryProvider).cacheMessage(message);
      _putMessage(message);

      final current = state.valueOrNull ?? const ChatState();
      if (current.conversation(message.conversationId) == null) {
        await refreshConversations();
      }
      if (current.activeConversationId == message.conversationId) {
        await markRead(message.conversationId);
      }
    }

    if (event.type == 'message.read') {
      final conversationId = event.data['conversation_id']?.toString();
      final readerId = event.data['reader_id']?.toString();
      final myID = ref.read(authControllerProvider).valueOrNull?.session?.user.id;
      if (conversationId == null || readerId == null || readerId == myID) {
        return;
      }

      final current = state.valueOrNull ?? const ChatState();
      final updated = current.messagesFor(conversationId).map((message) {
        if (message.senderId == myID && message.status != 'read') {
          return message.copyWith(status: 'read');
        }
        return message;
      }).toList();
      state = AsyncData(_replaceMessages(current, conversationId, updated));
    }
  }

  void _putMessage(ChatMessage message) {
    final current = state.valueOrNull ?? const ChatState();
    final messages = [...current.messagesFor(message.conversationId)];
    messages.removeWhere((candidate) {
      return candidate.id == message.id ||
          (message.clientId != null && candidate.clientId == message.clientId);
    });
    messages.add(message);
    messages.sort((a, b) => a.createdAt.compareTo(b.createdAt));

    final next = _replaceMessages(current, message.conversationId, messages);
    final conversations = next.conversations.map((conversation) {
      if (conversation.id == message.conversationId) {
        return conversation.copyWith(lastMessage: message);
      }
      return conversation;
    }).toList()
      ..sort(_sortConversations);

    state = AsyncData(next.copyWith(conversations: conversations));
  }

  ChatState _replaceMessages(
    ChatState current,
    String conversationId,
    List<ChatMessage> messages,
  ) {
    final next = Map<String, List<ChatMessage>>.from(
      current.messagesByConversation,
    );
    next[conversationId] = messages;
    return current.copyWith(messagesByConversation: next);
  }

  ChatState _upsertConversation(
    ChatState current,
    ChatConversation conversation,
  ) {
    final conversations = [...current.conversations];
    conversations.removeWhere((item) => item.id == conversation.id);
    conversations.add(conversation);
    conversations.sort(_sortConversations);
    return current.copyWith(conversations: conversations);
  }

  int _sortConversations(ChatConversation a, ChatConversation b) {
    final aTime = a.lastMessage?.createdAt ?? a.createdAt;
    final bTime = b.lastMessage?.createdAt ?? b.createdAt;
    return bTime.compareTo(aTime);
  }
}
