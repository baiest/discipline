/// Environment configuration
/// Edit this file to change API endpoints for different environments
class Env {
  // Development (local machine on LAN)
  // static const String authBaseUrl = 'http://192.168.1.6:8081';
  // static const String apiBaseUrl = 'http://192.168.1.6:8090';

  // Production (VPS direct access)
  static const String authBaseUrl = 'http://143.110.230.104:8081';
  static const String apiBaseUrl = 'http://143.110.230.104:8090';
  static const String wsBaseUrl = 'ws://143.110.230.104:8090';

  // Staging (uncomment to use)
  // static const String authBaseUrl = 'https://staging.discipline.com:8081';
  // static const String apiBaseUrl = 'https://staging.discipline.com:8090';
}
