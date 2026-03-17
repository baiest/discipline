import 'dart:async';
import 'dart:convert';
import 'dart:math';

import 'package:web_socket_channel/web_socket_channel.dart';

import 'package:discipline/core/config/env.dart';
import 'package:discipline/core/ws/notification_event.dart';

class WebSocketService {
  WebSocketChannel? _channel;
  final _controller = StreamController<NotificationEvent>.broadcast();
  Timer? _reconnectTimer;
  String? _token;
  int _retryCount = 0;
  bool _disposed = false;

  Stream<NotificationEvent> get events => _controller.stream;

  void connect(String token) {
    _token = token;
    _retryCount = 0;
    _connect();
  }

  void _connect() {
    if (_disposed || _token == null) return;

    final uri = Uri.parse('${Env.wsBaseUrl}/ws?token=$_token');
    _channel = WebSocketChannel.connect(uri);

    _channel!.stream.listen(
      (data) {
        _retryCount = 0;
        try {
          final json = jsonDecode(data as String) as Map<String, dynamic>;
          _controller.add(NotificationEvent.fromJson(json));
        } catch (_) {}
      },
      onDone: _scheduleReconnect,
      onError: (_) => _scheduleReconnect(),
      cancelOnError: true,
    );
  }

  void _scheduleReconnect() {
    if (_disposed || _token == null) return;
    _channel = null;

    final delay = Duration(
      seconds: min(30, 3 * pow(2, _retryCount).toInt()),
    );
    _retryCount++;

    _reconnectTimer?.cancel();
    _reconnectTimer = Timer(delay, _connect);
  }

  void disconnect() {
    _token = null;
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
    _channel?.sink.close();
    _channel = null;
  }

  void dispose() {
    _disposed = true;
    disconnect();
    _controller.close();
  }
}
