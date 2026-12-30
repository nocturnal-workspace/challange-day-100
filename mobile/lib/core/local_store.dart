/// In-memory offline-first adapter placeholder.
///
/// Replace this implementation with a durable local database while retaining
/// this interface, then synchronize queued changes when connectivity returns.
class LocalStore {
  LocalStore._();

  static final LocalStore instance = LocalStore._();
  final Map<String, Object?> _values = {};

  T? read<T>(String key) => _values[key] as T?;

  void write(String key, Object? value) {
    _values[key] = value;
  }
}
