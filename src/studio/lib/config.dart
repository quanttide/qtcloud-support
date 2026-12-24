/// 构建期配置：provider 与身份云基址一律由 --dart-define 注入，带线上默认值。
///
/// INTENT:
///   Core: 给 studio 提供网关与身份云地址，不内嵌任何凭据
///   Boundaries: 不读本机共享凭据文件（Web 端不可用），不做登录
///   Constraints: provider 默认 https://api.quanttide.com/qtcloud-support；
///     身份云默认由 provider 基址 origin 派生 `<origin>/qtcloud-auth`
///   Assumptions: URL 由构建参数给定，形如 `https://...`
///   Unresolved: 无
class StudioConfig {
  const StudioConfig({required this.apiBase, required this.authBase});

  /// provider 网关基址。
  final String apiBase;

  /// 身份云基址（OAuth2 password 登录）。
  final String authBase;

  factory StudioConfig.fromEnvironment() {
    final api = const String.fromEnvironment(
      'QTCLOUD_SUPPORT_API_BASE',
      defaultValue: 'https://api.quanttide.com/qtcloud-support',
    ).trim();
    final authDefined = const String.fromEnvironment(
      'QTCLOUD_AUTH_BASE_URL',
    ).trim();
    final auth = authDefined.isNotEmpty ? authDefined : deriveAuthBase(api);
    return StudioConfig(apiBase: api, authBase: auth);
  }

  /// 按身份云口径从网关基址派生 `<origin>/qtcloud-auth`。
  static String deriveAuthBase(String apiBase) {
    final uri = Uri.tryParse(apiBase);
    if (uri == null || !uri.hasScheme || !uri.hasAuthority) {
      return 'https://api.quanttide.com/qtcloud-auth';
    }
    return '${uri.scheme}://${uri.authority}/qtcloud-auth';
  }
}
