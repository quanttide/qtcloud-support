//! 命令共用传输层：取共享凭据令牌、发请求并打印响应体、读 JSON 文件、路径/查询参数编码。

use crate::whoami::{auth_issuer, describe_error, http_client, token};

/// 取令牌；缺令牌直接报错，不发请求。
pub fn need_token(base: &str) -> Result<String, String> {
    let issuer = auth_issuer(base);
    token(&issuer)
}

/// 发请求并打印响应体；非 2xx 按 `HTTP 状态码：code：message` 报错。
pub fn send(request: reqwest::blocking::RequestBuilder) -> Result<(), String> {
    let response = request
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

/// 读 JSON 文件正文（原样提交，不在 CLI 侧改字段名）。
pub fn read_body_file(path: &str) -> Result<String, String> {
    std::fs::read_to_string(path).map_err(|error| format!("读文件失败：{path}：{error}"))
}

/// 建共用 HTTP 客户端。
pub fn client() -> Result<reqwest::blocking::Client, String> {
    http_client()
}

/// 路径段或查询值百分号编码：只留 RFC 3986 unreserved 字符。
pub fn encode(value: &str) -> String {
    let mut out = String::with_capacity(value.len());
    for byte in value.as_bytes() {
        match byte {
            b'A'..=b'Z' | b'a'..=b'z' | b'0'..=b'9' | b'-' | b'.' | b'_' | b'~' => {
                out.push(char::from(*byte))
            }
            _ => out.push_str(&format!("%{byte:02X}")),
        }
    }
    out
}

/// 节点 id 含 `/`，按段编码后保留分隔符（`use/voucher` → `use/voucher`）。
pub fn encode_node(node: &str) -> String {
    node.split('/').map(encode).collect::<Vec<_>>().join("/")
}

/// 拼查询串：空列表返回空串，否则带前导 `?`。
pub fn query_string(pairs: &[(&str, String)]) -> String {
    if pairs.is_empty() {
        return String::new();
    }
    let joined = pairs
        .iter()
        .map(|(key, value)| format!("{key}={}", encode(value)))
        .collect::<Vec<_>>()
        .join("&");
    format!("?{joined}")
}
