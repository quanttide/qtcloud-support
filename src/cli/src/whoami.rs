//! 账号查询：按量潮惯例从共享凭据文件取令牌，只读查 `GET <基址>/me`。
//!
//! 凭据文件与身份云命令行共用：`QTCLOUD_CREDENTIALS` 优先，默认
//! `~/.config/quanttide/credentials.json`；按身份云地址分节，键是网关基址的 origin
//! 拼 `/qtcloud-auth`（照默认基址就是 `https://api.quanttide.com/qtcloud-auth`，
//! `QTCLOUD_AUTH_URL` 可覆盖），值里 `token` 形如 `qtpat_…`。本命令只读账号信息，不做登录、
//! 不自动签发令牌；没有令牌时直接报错并说明去哪里签。

use std::collections::BTreeMap;
use std::path::PathBuf;
use std::time::Duration;

use serde::Deserialize;
use serde_json::Value;

/// 网关基址环境变量（`--api-base` 未给时取它）。
pub const API_BASE_ENV: &str = "QTCLOUD_SUPPORT_API_BASE";

/// 默认网关基址。
pub const DEFAULT_API_BASE: &str = "https://api.quanttide.com/qtcloud-support";

/// 凭据文件环境变量。
pub const CREDENTIALS_ENV: &str = "QTCLOUD_CREDENTIALS";

/// 身份云地址环境变量（不给就按网关基址的 origin 推）。
pub const AUTH_URL_ENV: &str = "QTCLOUD_AUTH_URL";

/// 凭据文件里的一条记录（只取令牌，别的字段这里用不上）。
#[derive(Debug, Deserialize)]
struct Entry {
    token: String,
}

/// 解析网关基址：`--api-base` 优先，其次环境变量 `QTCLOUD_SUPPORT_API_BASE`，最后默认值。
pub fn resolve_base_url(cli_api_base: Option<&str>) -> String {
    cli_api_base
        .map(|value| value.trim().trim_end_matches('/').to_string())
        .filter(|value| !value.is_empty())
        .or_else(|| {
            std::env::var(API_BASE_ENV)
                .ok()
                .map(|value| value.trim().trim_end_matches('/').to_string())
                .filter(|value| !value.is_empty())
        })
        .unwrap_or_else(|| DEFAULT_API_BASE.to_string())
}

/// 身份云地址键：取网关基址的 origin（scheme://host[:port]）拼 `/qtcloud-auth`
/// —— 凭据文件按身份云地址分节，身份云不在网关子路径下，默认基址对应的键是
/// `https://api.quanttide.com/qtcloud-auth`。`QTCLOUD_AUTH_URL` 非空时直接取它。
pub fn auth_issuer(base: &str) -> String {
    if let Some(custom) = std::env::var(AUTH_URL_ENV)
        .ok()
        .map(|value| value.trim().trim_end_matches('/').to_string())
        .filter(|value| !value.is_empty())
    {
        return custom;
    }
    format!("{}/qtcloud-auth", origin_of(base))
}

/// 基址的 origin：去掉路径与尾斜杠，留 scheme://host[:port]。
fn origin_of(base: &str) -> String {
    let trimmed = base.trim().trim_end_matches('/');
    match trimmed.split_once("://") {
        Some((scheme, rest)) => {
            let host = rest.split('/').next().unwrap_or(rest);
            format!("{scheme}://{host}")
        }
        None => trimmed.to_string(),
    }
}

/// 凭据文件路径：`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`。
pub fn credentials_path() -> PathBuf {
    match std::env::var(CREDENTIALS_ENV) {
        Ok(custom) if !custom.is_empty() => PathBuf::from(custom),
        _ => {
            let home = std::env::var("HOME").unwrap_or_else(|_| ".".to_string());
            PathBuf::from(home).join(".config/quanttide/credentials.json")
        }
    }
}

/// 从凭据文本里取某一节的令牌。
pub fn token_from_text(text: &str, issuer: &str) -> Option<String> {
    let entries: BTreeMap<String, Entry> = serde_json::from_str(text).ok()?;
    entries
        .get(issuer)
        .map(|entry| entry.token.clone())
        .filter(|token| !token.trim().is_empty())
}

/// 取令牌；文件读不到、解析失败、没有这一节都要说清是哪种，别让人猜。
pub fn token(issuer: &str) -> Result<String, String> {
    let path = credentials_path();
    let text = std::fs::read_to_string(&path).map_err(|error| {
        format!(
            "取令牌失败：{}：{error}，先跑 qtcloud-auth login 登录身份云签发令牌（本命令不自动登录）",
            path.display()
        )
    })?;
    token_from_text(&text, issuer).ok_or_else(|| {
        format!(
            "取令牌失败：{}：没有 {issuer} 的令牌，先跑 qtcloud-auth login 登录身份云签发令牌（本命令不自动登录）",
            path.display()
        )
    })
}

/// 共用 HTTP 客户端。
pub fn http_client() -> Result<reqwest::blocking::Client, String> {
    reqwest::blocking::Client::builder()
        .timeout(Duration::from_secs(30))
        .build()
        .map_err(|error| format!("创建 HTTP 客户端失败：{error}"))
}

/// 从服务端错误体 `{"error":{"code","message"}}` 取 `code：message`；取不到就原样。
pub fn describe_error(body: &str) -> String {
    if let Ok(value) = serde_json::from_str::<Value>(body)
        && let Some(error) = value.get("error")
    {
        let code = error.get("code").and_then(Value::as_str);
        let message = error.get("message").and_then(Value::as_str);
        if let (Some(code), Some(message)) = (code, message) {
            return format!("{code}：{message}");
        }
        if let Some(message) = message {
            return message.to_string();
        }
        if let Some(code) = code {
            return code.to_string();
        }
    }
    let trimmed = body.trim();
    if trimmed.is_empty() {
        "（无响应体）".to_string()
    } else {
        trimmed.to_string()
    }
}

/// 执行 `whoami`：先取令牌（没有就不发请求），再 GET `<基址>/me` 打印账号 JSON。
pub fn run(base: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let issuer = auth_issuer(base);
    let token = token(&issuer)?;

    let endpoint = format!("{base}/me");
    let client = http_client()?;

    let response = client
        .get(&endpoint)
        .header("Authorization", format!("Bearer {token}"))
        .send()
        .map_err(|error| format!("请求失败：{error}"))?;

    let status = response.status();
    let body = response.text().unwrap_or_default();

    if status.is_success() {
        let trimmed = body.trim();
        if trimmed.is_empty() {
            return Err("服务端返回空响应体".to_string());
        }
        println!("{trimmed}");
        return Ok(());
    }

    Err(format!(
        "HTTP {}：{}",
        status.as_u16(),
        describe_error(&body)
    ))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn 按身份云地址取令牌() {
        let text = r#"{"https://api.example.com/qtcloud-auth":{"token":"qtpat_abc"}}"#;
        assert_eq!(
            token_from_text(text, "https://api.example.com/qtcloud-auth"),
            Some("qtpat_abc".to_string())
        );
        assert_eq!(
            token_from_text(text, "https://other.example.com/qtcloud-auth"),
            None
        );
        assert_eq!(token_from_text("{", "issuer"), None);
    }

    #[test]
    fn 身份云键是基址去尾斜杠拼qtcloud_auth() {
        assert_eq!(
            auth_issuer("http://127.0.0.1:8787/"),
            "http://127.0.0.1:8787/qtcloud-auth"
        );
        assert_eq!(
            auth_issuer("https://api.quanttide.com/qtcloud-support"),
            "https://api.quanttide.com/qtcloud-auth"
        );
    }

    #[test]
    fn 解析服务端错误体() {
        assert_eq!(
            describe_error(r#"{"error":{"code":"UNAUTHENTICATED","message":"令牌无效"}}"#),
            "UNAUTHENTICATED：令牌无效"
        );
        assert_eq!(describe_error(""), "（无响应体）");
    }
}
