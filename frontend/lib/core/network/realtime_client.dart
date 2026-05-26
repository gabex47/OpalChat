import 'dart:async';
import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'backend_config.dart';

final realtimeClientProvider = Provider<RealtimeClient>((ref) {
  final client = RealtimeClient();
  ref.onDispose(client.dispose);
  return client;
});

class RealtimeEvent {
  const RealtimeEvent({
    required this.type,
    required this.data,
  });

  final String type;
  final Map<String, dynamic> data;

  factory RealtimeEvent.fromJson(Map<String, dynamic> json) {
    return RealtimeEvent(
      type: json['type']?.toString() ?? '',
      data: json,
    );
  }
}

class RealtimeClient {
  WebSocketChannel? _channel;
  StreamSubscription<dynamic>? _subscription;
  String? _token;
  bool _connected = false;

  final _events = StreamController<RealtimeEvent>.broadcast();

  Stream<RealtimeEvent> get events => _events.stream;
  bool get isConnected => _connected;

  void connect(String token) {
    if (_connected && _token == token) {
      return;
    }

    _closeChannel();
    _token = token;
    _channel = WebSocketChannel.connect(BackendConfig.websocketUri(token));
    _connected = true;
    _subscription = _channel!.stream.listen(
      (payload) {
        try {
          final text = payload is List<int> ? utf8.decode(payload) : '$payload';
          final json = jsonDecode(text) as Map<String, dynamic>;
          _events.add(RealtimeEvent.fromJson(json));
        } catch (_) {
          _events.add(const RealtimeEvent(
            type: 'error',
            data: {'error': 'Could not read realtime event'},
          ));
        }
      },
      onDone: () => _connected = false,
      onError: (_) => _connected = false,
    );
  }

  bool send(Map<String, dynamic> event) {
    final channel = _channel;
    if (channel == null || !_connected) {
      return false;
    }

    channel.sink.add(jsonEncode(event));
    return true;
  }

  void disconnect() {
    _token = null;
    _closeChannel();
  }

  void dispose() {
    _events.close();
    _closeChannel();
  }

  void _closeChannel() {
    _connected = false;
    _subscription?.cancel();
    _subscription = null;
    _channel?.sink.close();
    _channel = null;
  }
}
