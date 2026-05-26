import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path/path.dart' as p;
import 'package:sqflite/sqflite.dart';

import '../../features/chat/models/chat_models.dart';
import '../../features/profile/models/user_profile.dart';

final localDatabaseProvider = Provider<LocalDatabase>((ref) => LocalDatabase());

class LocalDatabase {
  Database? _db;
  final Map<String, ChatConversation> _memoryConversations = {};
  final Map<String, ChatMessage> _memoryMessages = {};

  Future<Database> get _database async {
    if (kIsWeb) {
      throw UnsupportedError('SQLite cache is not available on web');
    }
    if (_db != null) {
      return _db!;
    }

    final dir = await getDatabasesPath();
    final path = p.join(dir, 'opalchat.db');
    _db = await openDatabase(
      path,
      version: 1,
      onCreate: (db, version) async {
        await db.execute('''
CREATE TABLE conversations (
  id TEXT PRIMARY KEY,
  created_at TEXT NOT NULL,
  other_user_json TEXT NOT NULL,
  last_message_json TEXT,
  unread_count INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT NOT NULL
)
''');
        await db.execute('''
CREATE TABLE messages (
  id TEXT PRIMARY KEY,
  conversation_id TEXT NOT NULL,
  sender_id TEXT NOT NULL,
  content TEXT NOT NULL,
  type TEXT NOT NULL,
  created_at TEXT NOT NULL,
  status TEXT NOT NULL,
  client_id TEXT
)
''');
        await db.execute(
          'CREATE INDEX idx_messages_conversation ON messages(conversation_id, created_at)',
        );
        await db.execute(
          'CREATE UNIQUE INDEX idx_messages_client ON messages(client_id) WHERE client_id IS NOT NULL',
        );
      },
    );

    return _db!;
  }

  Future<List<ChatConversation>> conversations() async {
    if (kIsWeb) {
      final values = _memoryConversations.values.toList();
      values.sort(_sortConversations);
      return values;
    }

    final db = await _database;
    final rows = await db.query('conversations', orderBy: 'updated_at DESC');
    return rows.map(_conversationFromRow).toList();
  }

  Future<void> upsertConversation(ChatConversation conversation) async {
    if (kIsWeb) {
      _memoryConversations[conversation.id] = conversation;
      return;
    }

    final db = await _database;
    await db.insert(
      'conversations',
      _conversationToRow(conversation),
      conflictAlgorithm: ConflictAlgorithm.replace,
    );
  }

  Future<void> upsertConversations(List<ChatConversation> conversations) async {
    for (final conversation in conversations) {
      await upsertConversation(conversation);
    }
  }

  Future<List<ChatMessage>> messages(String conversationId) async {
    if (kIsWeb) {
      final values = _memoryMessages.values
          .where((message) => message.conversationId == conversationId)
          .toList();
      values.sort((a, b) => a.createdAt.compareTo(b.createdAt));
      return values;
    }

    final db = await _database;
    final rows = await db.query(
      'messages',
      where: 'conversation_id = ?',
      whereArgs: [conversationId],
      orderBy: 'created_at ASC',
    );
    return rows.map(_messageFromRow).toList();
  }

  Future<void> upsertMessage(ChatMessage message) async {
    if (message.clientId != null) {
      await removePending(message.clientId!);
    }

    if (kIsWeb) {
      _memoryMessages[message.id] = message;
      return;
    }

    final db = await _database;
    await db.insert(
      'messages',
      _messageToRow(message),
      conflictAlgorithm: ConflictAlgorithm.replace,
    );
  }

  Future<void> upsertMessages(List<ChatMessage> messages) async {
    for (final message in messages) {
      await upsertMessage(message);
    }
  }

  Future<void> removePending(String clientId) async {
    if (kIsWeb) {
      _memoryMessages.removeWhere((_, message) => message.clientId == clientId);
      return;
    }

    final db = await _database;
    await db.delete(
      'messages',
      where: 'client_id = ?',
      whereArgs: [clientId],
    );
  }

  Map<String, Object?> _conversationToRow(ChatConversation conversation) {
    final updatedAt = conversation.lastMessage?.createdAt ?? conversation.createdAt;
    return {
      'id': conversation.id,
      'created_at': conversation.createdAt.toIso8601String(),
      'other_user_json': jsonEncode(conversation.otherUser.toJson()),
      'last_message_json': conversation.lastMessage == null
          ? null
          : jsonEncode(conversation.lastMessage!.toJson()),
      'unread_count': conversation.unreadCount,
      'updated_at': updatedAt.toIso8601String(),
    };
  }

  ChatConversation _conversationFromRow(Map<String, Object?> row) {
    final lastJson = row['last_message_json'] as String?;
    return ChatConversation(
      id: row['id'] as String,
      createdAt: DateTime.parse(row['created_at'] as String),
      otherUser: UserProfile.fromJson(
        Map<String, dynamic>.from(jsonDecode(row['other_user_json'] as String)),
      ),
      lastMessage: lastJson == null
          ? null
          : ChatMessage.fromJson(jsonDecode(lastJson) as Map<String, dynamic>),
      unreadCount: row['unread_count'] as int,
    );
  }

  Map<String, Object?> _messageToRow(ChatMessage message) {
    return {
      'id': message.id,
      'conversation_id': message.conversationId,
      'sender_id': message.senderId,
      'content': message.content,
      'type': message.type,
      'created_at': message.createdAt.toIso8601String(),
      'status': message.status,
      'client_id': message.clientId,
    };
  }

  ChatMessage _messageFromRow(Map<String, Object?> row) {
    return ChatMessage(
      id: row['id'] as String,
      conversationId: row['conversation_id'] as String,
      senderId: row['sender_id'] as String,
      content: row['content'] as String,
      type: row['type'] as String,
      createdAt: DateTime.parse(row['created_at'] as String),
      status: row['status'] as String,
      clientId: row['client_id'] as String?,
    );
  }

  int _sortConversations(ChatConversation a, ChatConversation b) {
    final aTime = a.lastMessage?.createdAt ?? a.createdAt;
    final bTime = b.lastMessage?.createdAt ?? b.createdAt;
    return bTime.compareTo(aTime);
  }
}
