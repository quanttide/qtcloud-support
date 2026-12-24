"""CLI ↔ provider 实跑：编译真实 Rust 二进制，按共享凭据约定对接 /me。"""

from __future__ import annotations

import json
import re
import subprocess
from pathlib import Path
from typing import Callable

import pytest

from conftest import REVOKED_TOKEN, TOKEN, USER

pytestmark = pytest.mark.e2e


def test_version_prints_cargo_version(run_cli: Callable[..., subprocess.CompletedProcess[str]], repo_root: Path) -> None:
    manifest = (repo_root / "src/cli/Cargo.toml").read_text(encoding="utf-8")
    version = re.search(r'^version = "([^"]+)"', manifest, re.MULTILINE).group(1)
    result = run_cli("version")
    assert result.returncode == 0, result.stderr
    assert result.stdout.strip() == f"qtcloud-support {version}"


@pytest.mark.parametrize("use_flag", [True, False])
def test_whoami_matches_provider_me(
    run_cli: Callable[..., subprocess.CompletedProcess[str]],
    identity_stub,
    provider: str,
    use_flag: bool,
) -> None:
    """--api-base 与 QTCLOUD_SUPPORT_API_BASE 两种入口都应落到同一 provider。"""
    args = ("--api-base", provider, "whoami") if use_flag else ("whoami",)
    before = len(identity_stub.requests)
    result = run_cli(*args)
    assert result.returncode == 0, result.stderr
    # provider /me 按 identity.User 结构体回包，会补齐空字段；核心账号字段须与身份云一致
    assert USER.items() <= json.loads(result.stdout).items()
    assert identity_stub.requests[before:] == [("/qtcloud-auth/userinfo", f"Bearer {TOKEN}")]


def test_whoami_without_credentials_fails_before_request(
    run_cli: Callable[..., subprocess.CompletedProcess[str]],
    identity_stub,
    tmp_path: Path,
) -> None:
    before = len(identity_stub.requests)
    result = run_cli("whoami", env_overrides={"QTCLOUD_CREDENTIALS": str(tmp_path / "missing.json")})
    assert result.returncode == 1
    assert result.stdout == ""
    assert result.stderr.startswith("错误：")
    assert "qtcloud-auth login" in result.stderr
    assert len(identity_stub.requests) == before  # 缺令牌不发请求


def test_whoami_propagates_provider_auth_error(
    run_cli: Callable[..., subprocess.CompletedProcess[str]],
    identity_stub,
    credentials_file: Path,
    tmp_path: Path,
) -> None:
    issuer = next(iter(json.loads(credentials_file.read_text(encoding="utf-8"))))
    bad = tmp_path / "revoked.json"
    bad.write_text(json.dumps({issuer: {"token": REVOKED_TOKEN}}), encoding="utf-8")

    before = len(identity_stub.requests)
    result = run_cli("whoami", env_overrides={"QTCLOUD_CREDENTIALS": str(bad)})
    assert result.returncode == 1
    assert "HTTP 401：token_revoked：令牌已撤销，请重新创建" in result.stderr
    assert len(identity_stub.requests) == before + 1
