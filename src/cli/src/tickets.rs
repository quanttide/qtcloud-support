//! 工单命令：提交、清单、单张（含日志）、追加日志、四格结局收格与客户两个动作。
//!
//! 工单与日志不公开：所有命令都带共享凭据令牌。日志只增不改——不提供改/删子命令，
//! 更正只能追加新日志并用 `--corrects <seq>` 指向被更正那条；结局四格平权
//! （已确认 / 超时 / 客户不回 / 转出），不设失败语义。字段与 provider 同名同形。

use serde_json::json;

use crate::transport::{client, encode, need_token, query_string, send};

fn with_auth(
    request: reqwest::blocking::RequestBuilder,
    token: &str,
) -> reqwest::blocking::RequestBuilder {
    request.header("Authorization", format!("Bearer {token}"))
}

/// `ticket submit --title … --customer … [--as <代号>]`：提交工单，代填落 `submitted_by`。
pub fn submit(
    base: &str,
    title: &str,
    customer: &str,
    submitted_by: Option<&str>,
) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let mut body = json!({ "title": title, "customer": customer });
    if let Some(value) = submitted_by {
        body["submitted_by"] = json!(value);
    }
    let request = with_auth(
        client()?
            .post(format!("{base}/tickets"))
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `ticket list [--status …] [--outcome …] [--limit …]`：工单清单。
pub fn list(
    base: &str,
    status: Option<&str>,
    outcome: Option<&str>,
    limit: Option<u32>,
) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let mut pairs: Vec<(&str, String)> = Vec::new();
    if let Some(value) = status {
        pairs.push(("status", value.to_string()));
    }
    if let Some(value) = outcome {
        pairs.push(("outcome", value.to_string()));
    }
    if let Some(value) = limit {
        pairs.push(("limit", value.to_string()));
    }
    let endpoint = format!("{base}/tickets{}", query_string(&pairs));
    send(with_auth(client()?.get(endpoint), &token))
}

/// `ticket get <no>`：单张工单 + 它的日志（工单号里的 `#` 百分号编码）。
pub fn get(base: &str, no: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let endpoint = format!("{base}/tickets/{}", encode(no));
    send(with_auth(client()?.get(endpoint), &token))
}

/// `ticket reply <no> --asked … --answered … --basis … [--outcome …] [--corrects <seq>]`：追加一条日志。
pub fn reply(
    base: &str,
    no: &str,
    asked: &str,
    answered: &str,
    basis: &str,
    outcome: Option<&str>,
    corrects: Option<u32>,
) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let mut body = json!({ "asked": asked, "answered": answered, "basis": basis });
    if let Some(value) = outcome {
        body["outcome"] = json!(value);
    }
    if let Some(value) = corrects {
        body["corrects"] = json!(value);
    }
    let endpoint = format!("{base}/tickets/{}/logs", encode(no));
    let request = with_auth(
        client()?
            .post(endpoint)
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `ticket close <no> --outcome …`：收格。
pub fn close(base: &str, no: &str, outcome: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = json!({ "outcome": outcome });
    let endpoint = format!("{base}/tickets/{}/close", encode(no));
    let request = with_auth(
        client()?
            .post(endpoint)
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `ticket confirm <no>`：客户动作一——确认。
pub fn confirm(base: &str, no: &str) -> Result<(), String> {
    customer_action(base, no, "confirm")
}

/// `ticket decline <no>`：客户动作二——不用了。
pub fn decline(base: &str, no: &str) -> Result<(), String> {
    customer_action(base, no, "decline")
}

fn customer_action(base: &str, no: &str, action: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let endpoint = format!("{base}/tickets/{}/{action}", encode(no));
    send(with_auth(client()?.post(endpoint), &token))
}
