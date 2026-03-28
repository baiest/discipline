/// Environment configuration
/// Edit this file to change API endpoints for different environments
class Env {
  // Development (local machine on LAN)
  // static const String authBaseUrl = 'http://192.168.1.6:8081';
  // static const String apiBaseUrl = 'http://192.168.1.6:8080';
  // static const String wsBaseUrl = 'ws://192.168.1.6:8080';

  // Production (Cloudflare Tunnel + notipline.win domain)
  static const String authBaseUrl = 'https://auth.notipline.win';
  static const String apiBaseUrl = 'https://api.notipline.win';
  static const String wsBaseUrl = 'wss://api.notipline.win';

  // Staging (uncomment to use)
  // static const String authBaseUrl = 'https://staging.notipline.win';
  // static const String apiBaseUrl = 'https://staging.notipline.win';
  // static const String wsBaseUrl = 'wss://staging.notipline.win';
}
