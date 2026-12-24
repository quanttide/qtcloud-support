//! 服务蓝图命令：读派生视图与维护骨架（阶段 / 节点 / 挂载 / 缺口）。
//!
//! 读口与写口都带共享凭据令牌（内部视角，能看到未上架问答与未闭环缺口）；
//! 字段与 provider 同名同形（阶段 `stage` / 节点 `<stage>/<slug>` / 泳道 `lane`）。

use serde_json::json;

use crate::transport::{client, encode, encode_node, need_token, query_string, send};

fn with_auth(
    request: reqwest::blocking::RequestBuilder,
    token: &str,
) -> reqwest::blocking::RequestBuilder {
    request.header("Authorization", format!("Bearer {token}"))
}

/// `blueprint show [--stage …] [--lane …] [--view journey|service]`。
pub fn show(
    base: &str,
    stage: Option<&str>,
    lane: Option<&str>,
    view: Option<&str>,
) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let mut pairs: Vec<(&str, String)> = Vec::new();
    if let Some(value) = stage {
        pairs.push(("stage", value.to_string()));
    }
    if let Some(value) = lane {
        pairs.push(("lane", value.to_string()));
    }
    if let Some(value) = view {
        pairs.push(("view", value.to_string()));
    }
    let endpoint = format!("{base}/blueprint{}", query_string(&pairs));
    send(with_auth(client()?.get(endpoint), &token))
}

/// `blueprint missing [--lane …]`：未闭环缺口清单。
pub fn missing(base: &str, lane: Option<&str>) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let mut pairs: Vec<(&str, String)> = Vec::new();
    if let Some(value) = lane {
        pairs.push(("lane", value.to_string()));
    }
    let endpoint = format!("{base}/blueprint/missing{}", query_string(&pairs));
    send(with_auth(client()?.get(endpoint), &token))
}

/// `blueprint node <node>`：单节点（坐标、挂载问答、关联工单与缺口）。
pub fn node(base: &str, node: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let endpoint = format!("{base}/blueprint/nodes/{}", encode_node(node));
    send(with_auth(client()?.get(endpoint), &token))
}

/// `blueprint stage <stage>`：单阶段切片。
pub fn stage(base: &str, stage: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let endpoint = format!("{base}/blueprint/stages/{}", encode(stage));
    send(with_auth(client()?.get(endpoint), &token))
}

/// `blueprint stage new <stage> --title … [--order …]`。
pub fn stage_new(base: &str, stage: &str, title: &str, order: Option<u32>) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = json!({ "stage": stage, "title": title, "order": order.unwrap_or(0) });
    let request = with_auth(
        client()?
            .post(format!("{base}/blueprint/stages"))
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `blueprint stage move <stage> --order <n>`：把阶段挪到第 n 位（1 起）。
pub fn stage_move(base: &str, stage: &str, order: u32) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = json!({ "order": order });
    let endpoint = format!("{base}/blueprint/stages/{}/move", encode(stage));
    let request = with_auth(
        client()?
            .post(endpoint)
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `blueprint node new <node> --lane … [--links slug,slug]`。
pub fn node_new(base: &str, node: &str, lane: &str, links: &[String]) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = json!({ "node": node, "lane": lane, "links": links });
    let request = with_auth(
        client()?
            .post(format!("{base}/blueprint/nodes"))
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `blueprint node link <node> --slug <slug>`：挂载一条问答。
pub fn node_link(base: &str, node: &str, slug: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = json!({ "slug": slug });
    let endpoint = format!("{base}/blueprint/nodes/{}/link", encode_node(node));
    let request = with_auth(
        client()?
            .post(endpoint)
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `blueprint node unlink <node> --slug <slug>`：解挂一条问答。
pub fn node_unlink(base: &str, node: &str, slug: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let endpoint = format!(
        "{base}/blueprint/nodes/{}/link/{}",
        encode_node(node),
        encode(slug)
    );
    send(with_auth(client()?.delete(endpoint), &token))
}

/// `blueprint gap new <node> --lane … --kind … --question …`。
pub fn gap_new(
    base: &str,
    node: &str,
    lane: &str,
    kind: &str,
    question: &str,
) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let body = json!({ "node": node, "lane": lane, "kind": kind, "question": question });
    let request = with_auth(
        client()?
            .post(format!("{base}/blueprint/gaps"))
            .header("Content-Type", "application/json")
            .body(body.to_string()),
        &token,
    );
    send(request)
}

/// `blueprint gap resolve <id>`：闭环缺口。
pub fn gap_resolve(base: &str, id: &str) -> Result<(), String> {
    gap_status(base, id, "resolve")
}

/// `blueprint gap reopen <id>`：重开缺口。
pub fn gap_reopen(base: &str, id: &str) -> Result<(), String> {
    gap_status(base, id, "reopen")
}

fn gap_status(base: &str, id: &str, action: &str) -> Result<(), String> {
    let base = base.trim_end_matches('/');
    let token = need_token(base)?;
    let endpoint = format!("{base}/blueprint/gaps/{}/{action}", encode(id));
    send(with_auth(client()?.post(endpoint), &token))
}
