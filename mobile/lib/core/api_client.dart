import 'dart:convert';
import 'dart:io';

/// Small standard-library API client; callers can keep local data available
/// when requests fail and retry queued writes when the network returns.
class ApiClient {
  ApiClient({this.baseUrl = 'http://10.0.2.2:8080'});

  final String baseUrl;
  final HttpClient _client = HttpClient();

  Future<Map<String, dynamic>> getJson(String path) async {
    final request = await _client.getUrl(Uri.parse('$baseUrl$path'));
    final response = await request.close();
    final text = await response.transform(utf8.decoder).join();
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw HttpException('API returned ${response.statusCode}', uri: request.uri);
    }
    return jsonDecode(text) as Map<String, dynamic>;
  }

  void close() => _client.close();
}
