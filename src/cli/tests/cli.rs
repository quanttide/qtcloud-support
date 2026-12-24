//! 命令行进程级测试：本机假网关（std TcpListener），禁真实网络。

use std::io::{Read, Write};
use std::net::TcpListener;
use std::path::{Path, PathBuf};
use std::process::{Command, Output};
use std::thread;

use qtcloud_support_cli::whoami::{API_BASE_ENV, CREDENTIALS_ENV, auth_issuer};

type FakeServer = (String, thread::JoinHandle<Vec<String>>);

/// 起一个假网关：回给定的状态码与响应体，收完 `expected` 条后返回请求头。
fn spawn_server(expected: usize, status: u16, body: &str) -> FakeServer {
    let listener = TcpListener::bind("127.0.0.1:0").expect("应能绑定本机端口");
    let addr = listener.local_addr().expect("应能取本地地址");
    let body = body.to_string();
    let handle = thread::spawn(move || {
        let mut heads = Vec::new();
        for _ in 0..expected {
            let (mut stream, _) = listener.accept().expect("应能接到请求");
            stream
                .set_read_timeout(Some(std::time::Duration::from_secs(5)))
                .ok();
            let mut raw = Vec::new();
            let mut buffer = [0u8; 1024];
            let head_end = loop {
                let read = stream.read(&mut buffer).expect("应能读请求");
                if read == 0 {
                    break raw.len();
                }
                raw.extend_from_slice(&buffer[..read]);
                if let Some(position) = raw.windows(4).position(|window| window == b"\r\n\r\n") {
                    break position + 4;
                }
            };
            let head = String::from_utf8_lossy(&raw[..head_end.saturating_sub(4)]).to_string();
            let reason = match status {
                200 => "OK",
                401 => "Unauthorized",
                502 => "Bad Gateway",
                _ => "Status",
            };
            let response = format!(
                "HTTP/1.1 {status} {reason}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
                body.len()
            );
            stream.write_all(response.as_bytes()).expect("应能回响应");
            stream.flush().ok();
            heads.push(head);
        }
        heads
    });
    (format!("http://{addr}"), handle)
}

fn run_clean(args: &[&str]) -> Command {
    let mut command = Command::new(env!("CARGO_BIN_EXE_qtcloud-support"));
    command.current_dir(env!("CARGO_MANIFEST_DIR"));
    for key in [
        "HTTP_PROXY",
        "HTTPS_PROXY",
        "ALL_PROXY",
        "http_proxy",
        "https_proxy",
        "all_proxy",
        "QTCLOUD_SUPPORT_API_BASE",
        "QTCLOUD_CREDENTIALS",
        "QTCLOUD_AUTH_URL",
    ] {
        command.env_remove(key);
    }
    command.args(args);
    command
}

fn temp_path(name: &str) -> PathBuf {
    std::env::temp_dir().join(format!(
        "qtcloud-support-cli-{}-{name}.json",
        std::process::id()
    ))
}

fn write_creds(base: &str, token: &str) -> PathBuf {
    let path = temp_path(&format!(
        "creds-{:?}",
        std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .expect("时钟应正常")
            .as_nanos()
    ));
    let key = auth_issuer(base);
    let creds = serde_json::json!({
        key: {"token": token, "name": "cli", "created_at": "2026-12-24T00:00:00Z"}
    });
    std::fs::write(&path, creds.to_string()).expect("应能写凭据文件");
    path
}

fn run_whoami(base: &str, creds_path: &Path, extra_args: &[&str]) -> Output {
    let mut command = run_clean(extra_args);
    command.env(API_BASE_ENV, base);
    command.env(CREDENTIALS_ENV, creds_path);
    command.arg("whoami");
    command.output().expect("应能启动 qtcloud-support")
}

#[test]
fn version_flag_prints_package_version() {
    let output = run_clean(&["--version"])
        .output()
        .expect("应能启动 qtcloud-support");

    assert_eq!(output.status.code(), Some(0));
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert_eq!(
        stdout.trim(),
        format!("qtcloud-support {}", env!("CARGO_PKG_VERSION"))
    );
}

#[test]
fn version_subcommand_prints_package_version() {
    let output = run_clean(&["version"])
        .output()
        .expect("应能启动 qtcloud-support");

    assert_eq!(output.status.code(), Some(0));
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert_eq!(
        stdout.trim(),
        format!("qtcloud-support {}", env!("CARGO_PKG_VERSION"))
    );
}

#[test]
fn 带令牌请求me并打印账号json() {
    let body = r#"{"sub":"u1","username":"alice","email":"alice@example.com"}"#;
    let (base, server) = spawn_server(1, 200, body);
    let creds_path = write_creds(&base, "qtpat_test_123");

    let output = run_whoami(&format!("{base}/"), &creds_path, &[]);
    let heads = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("\"username\":\"alice\""), "{stdout}");
    assert!(
        stdout.contains("\"email\":\"alice@example.com\""),
        "{stdout}"
    );
    assert_eq!(heads.len(), 1);
    let head = &heads[0];
    assert!(head.starts_with("GET /me "), "应请求路径 /me：{head}");
    let lower = head.to_ascii_lowercase();
    assert!(
        lower.contains("authorization: bearer qtpat_test_123"),
        "应带 Bearer 令牌：{head}"
    );
}

#[test]
fn api_base参数覆盖环境变量并拼出路径() {
    let body = r#"{"username":"alice"}"#;
    let (base, server) = spawn_server(1, 200, body);
    let creds_path = write_creds(&base, "qtpat_test_123");

    let output = run_clean(&["--api-base", &format!("{base}/gw/")])
        .env(API_BASE_ENV, "http://127.0.0.1:1")
        .env(CREDENTIALS_ENV, &creds_path)
        .arg("whoami")
        .output()
        .expect("应能启动 qtcloud-support");
    let heads = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    assert_eq!(heads.len(), 1);
    assert!(
        heads[0].starts_with("GET /gw/me "),
        "基址应生效并拼出 /me：{}",
        heads[0]
    );
}

#[test]
fn 无令牌直接报错且退出非零() {
    let creds_path = temp_path("empty");
    std::fs::write(&creds_path, "{}").expect("应能写空凭据文件");
    let output = run_whoami("http://127.0.0.1:1", &creds_path, &[]);
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(output.status.code(), Some(1), "无令牌应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("取令牌失败"), "{stderr}");
    assert!(stderr.contains("qtcloud-auth login"), "{stderr}");
    assert!(stderr.contains("本命令不自动登录"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}

#[test]
fn 凭据文件不存在时报错并说明去哪里签令牌() {
    let creds_path = temp_path("missing");
    let _ = std::fs::remove_file(&creds_path);
    let output = run_whoami("http://127.0.0.1:1", &creds_path, &[]);

    assert_eq!(output.status.code(), Some(1));
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("取令牌失败"), "{stderr}");
    assert!(stderr.contains("qtcloud-auth login"), "{stderr}");
}

#[test]
fn 服务端四百零一按错误体打印并退出非零() {
    let (base, server) = spawn_server(
        1,
        401,
        r#"{"error":{"code":"UNAUTHENTICATED","message":"令牌无效"}}"#,
    );
    let creds_path = write_creds(&base, "qtpat_bad");

    let output = run_whoami(&base, &creds_path, &[]);
    let heads = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(heads.len(), 1);
    assert_eq!(output.status.code(), Some(1), "401 应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("HTTP 401"), "{stderr}");
    assert!(stderr.contains("UNAUTHENTICATED：令牌无效"), "{stderr}");
}

type CaptureServer = (String, thread::JoinHandle<Vec<(String, String)>>);

/// 起一个假网关并收下请求体：返回 (head, body) 列表。
fn spawn_server_capture(expected: usize, status: u16, body: &str) -> CaptureServer {
    let listener = TcpListener::bind("127.0.0.1:0").expect("应能绑定本机端口");
    let addr = listener.local_addr().expect("应能取本地地址");
    let body = body.to_string();
    let handle = thread::spawn(move || {
        let mut captured = Vec::new();
        for _ in 0..expected {
            let (mut stream, _) = listener.accept().expect("应能接到请求");
            stream
                .set_read_timeout(Some(std::time::Duration::from_secs(5)))
                .ok();
            let mut raw = Vec::new();
            let mut buffer = [0u8; 1024];
            let head_end = loop {
                let read = stream.read(&mut buffer).expect("应能读请求");
                if read == 0 {
                    break raw.len();
                }
                raw.extend_from_slice(&buffer[..read]);
                if let Some(position) = raw.windows(4).position(|window| window == b"\r\n\r\n") {
                    break position + 4;
                }
            };
            let head = String::from_utf8_lossy(&raw[..head_end.saturating_sub(4)]).to_string();
            let content_length = head
                .lines()
                .find_map(|line| {
                    let (name, value) = line.split_once(':')?;
                    name.eq_ignore_ascii_case("content-length")
                        .then(|| value.trim().parse::<usize>().ok())
                        .flatten()
                })
                .unwrap_or(0);
            while raw.len() < head_end + content_length {
                let read = stream.read(&mut buffer).expect("应能读请求体");
                if read == 0 {
                    break;
                }
                raw.extend_from_slice(&buffer[..read]);
            }
            let request_body =
                String::from_utf8_lossy(&raw[head_end..(head_end + content_length).min(raw.len())])
                    .to_string();
            let reason = match status {
                200 => "OK",
                201 => "Created",
                409 => "Conflict",
                _ => "Status",
            };
            let response = format!(
                "HTTP/1.1 {status} {reason}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
                body.len()
            );
            stream.write_all(response.as_bytes()).expect("应能回响应");
            stream.flush().ok();
            captured.push((head, request_body));
        }
        captured
    });
    (format!("http://{addr}"), handle)
}

#[test]
fn faqs_new_上传请求体并带令牌() {
    let file = temp_path("faq-new");
    let file_body = r#"{"slug":"voucher","question":"代金券怎么用？","answer":"下单时抵扣"}"#;
    std::fs::write(&file, file_body).expect("应能写问答文件");

    let (base, server) = spawn_server_capture(
        1,
        201,
        r#"{"slug":"voucher","confidence":"未确认","published":false}"#,
    );
    let creds_path = write_creds(&base, "qtpat_test_123");

    let output = run_clean(&["--api-base", &base, "faqs", "new", file.to_str().unwrap()])
        .env(CREDENTIALS_ENV, &creds_path)
        .output()
        .expect("应能启动 qtcloud-support");
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);
    let _ = std::fs::remove_file(&file);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    let stdout = String::from_utf8_lossy(&output.stdout);
    assert!(stdout.contains("\"confidence\":\"未确认\""), "{stdout}");
    assert_eq!(requests.len(), 1);
    let (head, body) = &requests[0];
    assert!(head.starts_with("POST /faqs "), "应提交 /faqs：{head}");
    assert!(
        head.to_ascii_lowercase()
            .contains("authorization: bearer qtpat_test_123"),
        "应带 Bearer 令牌：{head}"
    );
    assert_eq!(
        serde_json::from_str::<serde_json::Value>(body).expect("请求体应是 JSON"),
        serde_json::from_str::<serde_json::Value>(file_body).expect("文件应是 JSON")
    );
}

#[test]
fn faqs_new_无令牌直接报错且不发请求() {
    let file = temp_path("faq-no-token");
    std::fs::write(&file, r#"{"slug":"voucher"}"#).expect("应能写问答文件");
    let creds_path = temp_path("empty-faqs");
    std::fs::write(&creds_path, "{}").expect("应能写空凭据文件");

    let output = run_clean(&[
        "--api-base",
        "http://127.0.0.1:1",
        "faqs",
        "new",
        file.to_str().unwrap(),
    ])
    .env(CREDENTIALS_ENV, &creds_path)
    .output()
    .expect("应能启动 qtcloud-support");
    let _ = std::fs::remove_file(&creds_path);
    let _ = std::fs::remove_file(&file);

    assert_eq!(output.status.code(), Some(1), "无令牌应退出 1");
    let stderr = String::from_utf8_lossy(&output.stderr);
    assert!(stderr.contains("取令牌失败"), "{stderr}");
    assert!(stderr.contains("qtcloud-auth login"), "{stderr}");
    assert!(!stderr.contains("请求失败"), "{stderr}");
}

#[test]
fn faqs_list_public_无需令牌() {
    let (base, server) = spawn_server_capture(1, 200, "[]");
    let creds_path = temp_path("missing-faqs");

    let output = run_clean(&["--api-base", &base, "faqs", "list", "--published"])
        .env(CREDENTIALS_ENV, &creds_path)
        .output()
        .expect("应能启动 qtcloud-support");
    let requests = server.join().expect("假网关线程应正常结束");

    assert_eq!(output.status.code(), Some(0), "公开读口应退出 0");
    assert_eq!(String::from_utf8_lossy(&output.stdout).trim(), "[]");
    assert_eq!(requests.len(), 1);
    let (head, _) = &requests[0];
    assert!(head.starts_with("GET /faqs "), "应请求 /faqs：{head}");
    assert!(
        !head.to_ascii_lowercase().contains("authorization:"),
        "公开读口不应带令牌：{head}"
    );
}

#[test]
fn ticket_submit_代填带submitted_by与令牌() {
    let (base, server) = spawn_server_capture(
        1,
        201,
        r#"{"no":"2026-12-24#1","title":"代金券怎么用","customer":"客户 H","submitted_by":"内部-01"}"#,
    );
    let creds_path = write_creds(&base, "qtpat_test_123");

    let output = run_clean(&[
        "--api-base",
        &base,
        "ticket",
        "submit",
        "--title",
        "代金券怎么用",
        "--customer",
        "客户 H",
        "--as",
        "内部-01",
    ])
    .env(CREDENTIALS_ENV, &creds_path)
    .output()
    .expect("应能启动 qtcloud-support");
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    assert!(String::from_utf8_lossy(&output.stdout).contains("\"no\":\"2026-12-24#1\""));
    let (head, body) = &requests[0];
    assert!(
        head.starts_with("POST /tickets "),
        "应提交 /tickets：{head}"
    );
    assert!(
        head.to_ascii_lowercase()
            .contains("authorization: bearer qtpat_test_123"),
        "应带 Bearer 令牌：{head}"
    );
    assert_eq!(
        serde_json::from_str::<serde_json::Value>(body).expect("请求体应是 JSON"),
        serde_json::json!({"title": "代金券怎么用", "customer": "客户 H", "submitted_by": "内部-01"})
    );
}

#[test]
fn ticket_get_工单号井号百分号编码() {
    let (base, server) = spawn_server_capture(1, 200, r#"{"no":"2026-12-24#1","logs":[]}"#);
    let creds_path = write_creds(&base, "qtpat_test_123");

    let output = run_clean(&["--api-base", &base, "ticket", "get", "2026-12-24#1"])
        .env(CREDENTIALS_ENV, &creds_path)
        .output()
        .expect("应能启动 qtcloud-support");
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    let (head, _) = &requests[0];
    assert!(
        head.starts_with("GET /tickets/2026-12-24%231 "),
        "# 应编码为 %23：{head}"
    );
}

#[test]
fn blueprint_show_带查询参数且node_link走嵌套路径() {
    let (base, server) = spawn_server_capture(
        2,
        200,
        r#"{"node":"use/voucher","links":["homework-submit-link"]}"#,
    );
    let creds_path = write_creds(&base, "qtpat_test_123");

    let show = run_clean(&[
        "--api-base",
        &base,
        "blueprint",
        "show",
        "--stage",
        "use",
        "--lane",
        "backstage",
        "--view",
        "journey",
    ])
    .env(CREDENTIALS_ENV, &creds_path)
    .output()
    .expect("应能启动 qtcloud-support");
    let link = run_clean(&[
        "--api-base",
        &base,
        "blueprint",
        "node",
        "link",
        "use/voucher",
        "--slug",
        "homework-submit-link",
    ])
    .env(CREDENTIALS_ENV, &creds_path)
    .output()
    .expect("应能启动 qtcloud-support");
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(show.status.code(), Some(0), "show 应退出 0");
    assert_eq!(link.status.code(), Some(0), "node link 应退出 0");
    let (show_head, _) = &requests[0];
    assert!(
        show_head.starts_with("GET /blueprint?stage=use&lane=backstage&view=journey "),
        "查询参数应按 provider 同名同形：{show_head}"
    );
    let (link_head, link_body) = &requests[1];
    assert!(
        link_head.starts_with("POST /blueprint/nodes/use/voucher/link "),
        "节点路径应保留阶段前缀：{link_head}"
    );
    assert_eq!(
        serde_json::from_str::<serde_json::Value>(link_body).expect("请求体应是 JSON"),
        serde_json::json!({"slug": "homework-submit-link"})
    );
}

#[test]
fn blueprint_gap_new_请求体字段与provider同名() {
    let (base, server) = spawn_server_capture(1, 201, r#"{"id":"gap-1","status":"open"}"#);
    let creds_path = write_creds(&base, "qtpat_test_123");

    let output = run_clean(&[
        "--api-base",
        &base,
        "blueprint",
        "gap",
        "new",
        "use/voucher",
        "--lane",
        "support",
        "--kind",
        "知识",
        "--question",
        "活动券规则未覆盖",
    ])
    .env(CREDENTIALS_ENV, &creds_path)
    .output()
    .expect("应能启动 qtcloud-support");
    let requests = server.join().expect("假网关线程应正常结束");
    let _ = std::fs::remove_file(&creds_path);

    assert_eq!(output.status.code(), Some(0), "成功应退出 0");
    let (head, body) = &requests[0];
    assert!(head.starts_with("POST /blueprint/gaps "), "{head}");
    assert_eq!(
        serde_json::from_str::<serde_json::Value>(body).expect("请求体应是 JSON"),
        serde_json::json!({
            "node": "use/voucher",
            "lane": "support",
            "kind": "知识",
            "question": "活动券规则未覆盖"
        })
    );
}
