//! 问答档案（FAQ）命令：入档、修订、背书、上架与查看。
//!
//! 所有动作落在 provider 的 `/faqs` 资源上，字段与 provider 同名同形（不转驼峰）：
//! 读面（`list`／`get`）默认公开，写面（`new`／`revise`／`promote`／`publish`／`unpublish`）
//! 一律取共享凭据里的身份云令牌，没有令牌就报错指去登录，不发请求。
//! `list` 不带 `--published` 时看全部在位条目，带令牌走 `?include=all`；`--published`
//! 只看已上架的公开口径，不需要令牌。

use serde_json::json;

use crate::whoami::{auth_issuer, describe_error, http_client, token};

/// 取令牌；缺令牌直接报错，不发请求。
fn need_token(base: &str) -> Result<String, String> {
    let issuer = auth_issuer(base);
    token(&issuer)
}

/// 发请求并打印响应体；非 2xx 按 `HTTP 状态码：code：message` 报错。
fn send(request: reqwest::blocking::RequestBuilder) -> Result<(), String> {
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

fn read_body_file(path: &str) -> Result<String, String> {
    std::fs::read_to_string(path).map_err(|error| format!("读文件失败：{path}：{error}"))
}

/// `faqs list`：默认带令牌看全部在位条目；`published` 只看已上架的公开口径。
pub fn list(base: &str, published: bool) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let client = http_client()?;
    let endpoint = if published {
        format!("{base}/faqs")
    } else {
        format!("{base}/faqs?include=all")
    };
    let mut request = client.get(&endpoint);
    if !published {
        let token = need_token(base)?;
        request = request.header("Authorization", format!("Bearer {token}"));
    }
    send(request)
}

/// `faqs get <slug>`：读单条在位版本。
pub fn get(base: &str, slug: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let client = http_client()?;
    send(client.get(format!("{base}/faqs/{slug}")))
}

/// `faqs new <file>`：快路入档，请求体取文件里的 JSON（与 `POST /faqs` 同形）。
pub fn new(base: &str, file: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = read_body_file(file)?;
    let client = http_client()?;
    send(
        client
            .post(format!("{base}/faqs"))
            .header("Authorization", format!("Bearer {token}"))
            .header("Content-Type", "application/json")
            .body(body),
    )
}

/// `faqs revise <slug> <file>`：整份顶替，旧版退位。
pub fn revise(base: &str, slug: &str, file: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = read_body_file(file)?;
    let client = http_client()?;
    send(
        client
            .put(format!("{base}/faqs/{slug}"))
            .header("Authorization", format!("Bearer {token}"))
            .header("Content-Type", "application/json")
            .body(body),
    )
}

/// `faqs promote <slug> --from-ticket <no>`：慢路，带一条工单日志来源转已确认。
pub fn promote(base: &str, slug: &str, from_ticket: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = json!({
        "sources": [{ "type": "工单日志", "ref": from_ticket }]
    })
    .to_string();
    let client = http_client()?;
    send(
        client
            .post(format!("{base}/faqs/{slug}/promote"))
            .header("Authorization", format!("Bearer {token}"))
            .header("Content-Type", "application/json")
            .body(body),
    )
}

/// `faqs publish <slug>`：上架。
pub fn publish(base: &str, slug: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let client = http_client()?;
    send(
        client
            .post(format!("{base}/faqs/{slug}/publish"))
            .header("Authorization", format!("Bearer {token}")),
    )
}

/// `faqs unpublish <slug>`：撤下。
pub fn unpublish(base: &str, slug: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let client = http_client()?;
    send(
        client
            .post(format!("{base}/faqs/{slug}/unpublish"))
            .header("Authorization", format!("Bearer {token}")),
    )
}
