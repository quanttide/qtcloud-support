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


def test_faqs_upload_revise_promote_publish_roundtrip(
    run_cli: Callable[..., subprocess.CompletedProcess[str]],
    api,
    tmp_path: Path,
) -> None:
    """faqs new 经真实 provider 入档：未确认、未上架，走完慢路背书与上架后对外可取，修订顶替旧版。"""
    slug = "voucher-cli-upload"
    draft = tmp_path / "faq.json"
    draft.write_text(
        json.dumps(
            {
                "slug": slug,
                "question": "代金券怎么用、怎么挣？",
                "answer": "下单时抵扣；获得路径见当期政策。",
                "conditions": [{"when": "券由活动发放", "answer": "仅限指定服务"}],
                "basis": "查了当期政策",
            },
            ensure_ascii=False,
        ),
        encoding="utf-8",
    )

    created = run_cli("faqs", "new", str(draft))
    assert created.returncode == 0, created.stderr
    payload = json.loads(created.stdout)
    assert payload["slug"] == slug
    assert payload["confidence"] == "未确认"
    assert payload["published"] is False
    assert payload["version"] == 1

    # 公开读口看不到未上架的条目；内部视角（--published 之前的默认列全）看得到
    assert api.get("/faqs", token=None).json() == []
    listed = run_cli("faqs", "list")
    assert listed.returncode == 0, listed.stderr
    assert any(item["slug"] == slug for item in json.loads(listed.stdout))

    ticket = api.post("/tickets", json={"title": "代金券怎么用", "customer": "客户 H"})
    assert ticket.status_code == 201, ticket.text
    promoted = run_cli("faqs", "promote", slug, "--from-ticket", ticket.json()["no"])
    assert promoted.returncode == 0, promoted.stderr
    assert json.loads(promoted.stdout)["confidence"] == "已确认"

    published = run_cli("faqs", "publish", slug)
    assert published.returncode == 0, published.stderr
    assert json.loads(published.stdout)["published"] is True
    public = api.get("/faqs", token=None)
    assert [item["slug"] for item in public.json()] == [slug]

    fetched = run_cli("faqs", "get", slug)
    assert fetched.returncode == 0, fetched.stderr
    assert json.loads(fetched.stdout)["question"] == "代金券怎么用、怎么挣？"

    revision = tmp_path / "faq-revise.json"
    revision.write_text(
        json.dumps({"question": "代金券怎么用？", "answer": "下单时直接抵扣"}, ensure_ascii=False),
        encoding="utf-8",
    )
    revised = run_cli("faqs", "revise", slug, str(revision))
    assert revised.returncode == 0, revised.stderr
    payload = json.loads(revised.stdout)
    assert payload["version"] == 2
    assert payload["answer"] == "下单时直接抵扣"
    assert payload["confidence"] == "已确认"
    assert payload["published"] is True

    unpublished = run_cli("faqs", "unpublish", slug)
    assert unpublished.returncode == 0, unpublished.stderr
    assert api.get("/faqs", token=None).json() == []
    assert run_cli("faqs", "list", "--published").stdout.strip() == "[]"
