"""端到端测试基座：本地网关 + 真实 Go provider（file 驱动）+ 身份云 stub + 真实 CLI 二进制。

网关复刻生产拓扑（同源入口）：
  <origin>/qtcloud-support/*  → provider（剥前缀）
  <origin>/qtcloud-auth/*     → 身份云 stub

这样 CLI 从 --api-base 推的凭据分节键与 provider 从 QTCLOUD_SUPPORT_API_BASE_URL
推的身份云上游地址完全一致，能真实验证「共享凭据 + /me 回查」链路。
不连线上网关、不碰真实对象存储与凭据文件；每个测试独立 store，可在 CI 无状态执行。
"""

from __future__ import annotations

import json
import os
import socket
import subprocess
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Callable
from urllib.parse import quote

import pytest
import requests

TOKEN = "qtpat_e2e"
REVOKED_TOKEN = "qtpat_bad"
USER = {"sub": "u-e2e", "username": "e2e", "email": "e2e@example.com"}


class IdentityStub:
    """身份云最小实现：只回 /qtcloud-auth/userinfo，按令牌判身份。"""

    def __init__(self) -> None:
        self.requests: list[tuple[str, str]] = []
        self._server: ThreadingHTTPServer | None = None
        self._thread: threading.Thread | None = None

    @property
    def origin(self) -> str:
        assert self._server is not None
        return f"http://127.0.0.1:{self._server.server_port}"

    def start(self) -> None:
        stub = self

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self) -> None:  # noqa: N802
                auth = self.headers.get("Authorization", "")
                stub.requests.append((self.path, auth))
                if self.path != "/qtcloud-auth/userinfo":
                    self.send_response(404)
                    self.end_headers()
                    return
                if auth == f"Bearer {TOKEN}":
                    body = json.dumps(USER).encode()
                    status = 200
                    payload: dict = USER
                else:
                    status = 401
                    payload = {
                        "error": "token_revoked" if auth == f"Bearer {REVOKED_TOKEN}" else "invalid_token"
                    }
                    body = json.dumps(payload).encode()
                self.send_response(status)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, fmt: str, *args: object) -> None:
                return

        self._server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self._thread = threading.Thread(target=self._server.serve_forever, daemon=True)
        self._thread.start()

    def stop(self) -> None:
        if self._server is not None:
            self._server.shutdown()
            self._server.server_close()
        if self._thread is not None:
            self._thread.join(timeout=5)


class LocalGateway:
    """把 provider 与身份云挂到同一个 origin 下，模拟 api.quanttide.com 网关。"""

    def __init__(self, provider_port: int, identity_origin: str) -> None:
        self.provider_port = provider_port
        self.identity_origin = identity_origin
        self._server: ThreadingHTTPServer | None = None
        self._thread: threading.Thread | None = None

    @property
    def origin(self) -> str:
        assert self._server is not None
        return f"http://127.0.0.1:{self._server.server_port}"

    def start(self) -> None:
        gateway = self

        class Handler(BaseHTTPRequestHandler):
            def _forward(self) -> None:
                path = self.path
                if path.startswith("/qtcloud-auth/"):
                    upstream = gateway.identity_origin + path
                elif path == "/qtcloud-support" or path.startswith("/qtcloud-support/"):
                    upstream = f"http://127.0.0.1:{gateway.provider_port}" + path.removeprefix(
                        "/qtcloud-support"
                    )
                else:
                    self.send_response(404)
                    self.end_headers()
                    return

                length = int(self.headers.get("Content-Length", "0") or 0)
                body = self.rfile.read(length) if length else None
                headers = {k: v for k, v in self.headers.items() if k.lower() not in {"host", "connection"}}
                try:
                    resp = requests.request(
                        self.command, upstream, headers=headers, data=body, timeout=10, allow_redirects=False
                    )
                except requests.RequestException:
                    self.send_response(502)
                    self.end_headers()
                    return
                self.send_response(resp.status_code)
                for key, value in resp.headers.items():
                    if key.lower() not in {"connection", "content-length", "transfer-encoding"}:
                        self.send_header(key, value)
                self.send_header("Content-Length", str(len(resp.content)))
                self.end_headers()
                self.wfile.write(resp.content)

            def do_GET(self) -> None:  # noqa: N802
                self._forward()

            def do_POST(self) -> None:  # noqa: N802
                self._forward()

            def do_PUT(self) -> None:  # noqa: N802
                self._forward()

            def do_DELETE(self) -> None:  # noqa: N802
                self._forward()

            def log_message(self, fmt: str, *args: object) -> None:
                return

        self._server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self._thread = threading.Thread(target=self._server.serve_forever, daemon=True)
        self._thread.start()

    def stop(self) -> None:
        if self._server is not None:
            self._server.shutdown()
            self._server.server_close()
        if self._thread is not None:
            self._thread.join(timeout=5)


def _free_port() -> int:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


@pytest.fixture(scope="session")
def repo_root() -> Path:
    return Path(__file__).resolve().parents[1]


@pytest.fixture(scope="session")
def provider_bin(tmp_path_factory: pytest.TempPathFactory, repo_root: Path) -> Path:
    out = tmp_path_factory.mktemp("provider-bin") / "qtcloud-support-provider"
    subprocess.run(
        ["go", "build", "-o", str(out), "./cmd/server"],
        cwd=repo_root / "src/provider",
        check=True,
        capture_output=True,
        text=True,
    )
    return out


@pytest.fixture(scope="session")
def cli_bin(repo_root: Path) -> Path:
    cli_dir = repo_root / "src/cli"
    subprocess.run(
        ["cargo", "build", "--quiet"],
        cwd=cli_dir,
        check=True,
        capture_output=True,
        text=True,
    )
    bin_path = cli_dir / "target/debug/qtcloud-support"
    assert bin_path.is_file(), "cargo build 未产出 qtcloud-support 二进制"
    return bin_path


@pytest.fixture
def identity_stub() -> IdentityStub:
    stub = IdentityStub()
    stub.start()
    yield stub
    stub.stop()


@pytest.fixture
def provider(tmp_path: Path, provider_bin: Path, identity_stub: IdentityStub) -> str:
    """启动 provider + 同源网关，返回 CLI/客户端共用的 <origin>/qtcloud-support 基址。"""
    internal_port = _free_port()
    gateway = LocalGateway(internal_port, identity_stub.origin)
    gateway.start()

    env = os.environ.copy()
    env.update(
        {
            "QTCLOUD_SUPPORT_PORT": str(internal_port),
            "QTCLOUD_SUPPORT_API_BASE_URL": gateway.origin,
            "QTCLOUD_SUPPORT_STORE_DRIVER": "file",
            "QTCLOUD_SUPPORT_STORE_PATH": str(tmp_path / "store"),
            "QTCLOUD_SUPPORT_STORE_KEY": "support.json",
            "QTCLOUD_SUPPORT_LOG_LEVEL": "warn",
        }
    )
    proc = subprocess.Popen(
        [str(provider_bin)],
        env=env,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
    )
    base = f"{gateway.origin}/qtcloud-support"
    deadline = time.monotonic() + 20
    try:
        while time.monotonic() < deadline:
            if proc.poll() is not None:
                output = proc.stdout.read() if proc.stdout else ""
                pytest.fail(f"provider 启动失败：{output}")
            try:
                if requests.get(f"{base}/healthz", timeout=0.5).status_code == 200:
                    break
            except requests.RequestException:
                time.sleep(0.05)
        else:
            pytest.fail("provider /healthz 20 秒内未就绪")
        yield base
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait(timeout=5)
        gateway.stop()


class ProviderClient:
    """带身份令牌的 provider HTTP 客户端；公开读口可用 token=None。"""

    def __init__(self, base: str) -> None:
        self.base = base

    def request(self, method: str, path: str, *, token: str | None = TOKEN, **kwargs: object):
        headers = dict(kwargs.pop("headers", {}) or {})
        if token is not None:
            headers["Authorization"] = f"Bearer {token}"
        return requests.request(method, f"{self.base}{path}", headers=headers, timeout=10, **kwargs)

    def get(self, path: str, **kwargs: object):
        return self.request("GET", path, **kwargs)

    def post(self, path: str, **kwargs: object):
        return self.request("POST", path, **kwargs)

    def put(self, path: str, **kwargs: object):
        return self.request("PUT", path, **kwargs)

    def delete(self, path: str, **kwargs: object):
        return self.request("DELETE", path, **kwargs)


@pytest.fixture
def api(provider: str) -> ProviderClient:
    return ProviderClient(provider)


@pytest.fixture
def credentials_file(tmp_path: Path, provider: str) -> Path:
    """按 CLI 约定分节写共享凭据：键是 <provider origin>/qtcloud-auth。"""
    from urllib.parse import urlparse

    issuer = f"{urlparse(provider).scheme}://{urlparse(provider).netloc}/qtcloud-auth"
    path = tmp_path / "credentials.json"
    path.write_text(json.dumps({issuer: {"token": TOKEN}}, ensure_ascii=False), encoding="utf-8")
    return path


@pytest.fixture
def run_cli(
    cli_bin: Path, provider: str, credentials_file: Path
) -> Callable[..., subprocess.CompletedProcess[str]]:
    def invoke(*args: str, env_overrides: dict[str, str] | None = None) -> subprocess.CompletedProcess[str]:
        env = os.environ.copy()
        env.pop("QTCLOUD_AUTH_URL", None)
        env.update(
            {
                "QTCLOUD_SUPPORT_API_BASE": provider,
                "QTCLOUD_CREDENTIALS": str(credentials_file),
            }
        )
        if env_overrides:
            env.update(env_overrides)
        return subprocess.run(
            [str(cli_bin), *args],
            env=env,
            capture_output=True,
            text=True,
            timeout=15,
        )

    return invoke


def ticket_path(no: str) -> str:
    """工单号含 #，按 provider.md 约定做百分号编码。"""
    return "/tickets/" + quote(no, safe="")
