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


def test_ticket_faq_blueprint_full_chain(
    run_cli: Callable[..., subprocess.CompletedProcess[str]],
    tmp_path: Path,
) -> None:
    """三板块命令链在真实 provider 上跑通：提工单 → 日志 → 收格 → 确认 → 出问答 → 上架 → 蓝图读到。"""
    submitted = run_cli("ticket", "submit", "--title", "代金券怎么用", "--customer", "客户 H", "--as", "内部-01")
    assert submitted.returncode == 0, submitted.stderr
    ticket = json.loads(submitted.stdout)
    assert ticket["status"] == "待应答"
    assert ticket["submitted_by"] == "内部-01"
    no = ticket["no"]

    replied = run_cli(
        "ticket",
        "reply",
        no,
        "--asked",
        "代金券怎么用？",
        "--answered",
        "下单时抵扣。",
        "--basis",
        "查了当期政策",
    )
    assert replied.returncode == 0, replied.stderr
    assert json.loads(replied.stdout)["seq"] == 1

    closed = run_cli("ticket", "close", no, "--outcome", "已确认")
    assert closed.returncode == 0, closed.stderr
    assert json.loads(closed.stdout)["status"] == "已结束"

    confirmed = run_cli("ticket", "confirm", no)
    assert confirmed.returncode == 0, confirmed.stderr
    assert json.loads(confirmed.stdout)["done"] is True

    fetched = run_cli("ticket", "get", no)
    assert fetched.returncode == 0, fetched.stderr
    detail = json.loads(fetched.stdout)
    assert detail["logs"][0]["confirmed"] is True
    assert detail["outcome"] == "已确认"

    listed = run_cli("ticket", "list", "--status", "已结束", "--limit", "1")
    assert listed.returncode == 0, listed.stderr
    assert [item["no"] for item in json.loads(listed.stdout)] == [no]

    # 客户第二动作：不用了
    second = run_cli("ticket", "submit", "--title", "课时怎么看", "--customer", "客户 H")
    assert second.returncode == 0, second.stderr
    second_no = json.loads(second.stdout)["no"]
    assert run_cli("ticket", "reply", second_no, "--asked", "课时怎么看", "--answered", "登录后进学习页", "--basis", "课程页说明").returncode == 0
    declined = run_cli("ticket", "decline", second_no)
    assert declined.returncode == 0, declined.stderr
    assert json.loads(declined.stdout)["outcome"] == "客户不回"

    slug = "voucher-cli-chain"
    draft = tmp_path / "faq.json"
    draft.write_text(
        json.dumps(
            {"slug": slug, "question": "代金券怎么用？", "answer": "下单时抵扣。", "basis": "由工单日志整理"},
            ensure_ascii=False,
        ),
        encoding="utf-8",
    )
    assert run_cli("faqs", "new", str(draft)).returncode == 0
    assert run_cli("faqs", "promote", slug, "--from-ticket", no).returncode == 0
    assert run_cli("faqs", "publish", slug).returncode == 0

    stage = run_cli("blueprint", "stage", "new", "use", "--title", "使用", "--order", "1")
    assert stage.returncode == 0, stage.stderr
    node = run_cli("blueprint", "node", "new", "use/voucher", "--lane", "backstage", "--links", slug)
    assert node.returncode == 0, node.stderr
    assert json.loads(node.stdout)["links"] == [slug]

    view = run_cli("blueprint", "node", "use/voucher")
    assert view.returncode == 0, view.stderr
    node_view = json.loads(view.stdout)
    assert [item["slug"] for item in node_view["faqs"]] == [slug]
    assert node_view["faqs"][0]["confidence"] == "已确认"
    assert no in node_view["tickets"]

    slice_resp = run_cli("blueprint", "stage", "use")
    assert slice_resp.returncode == 0, slice_resp.stderr
    assert json.loads(slice_resp.stdout)["stage"]["stage"] == "use"

    gap = run_cli(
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
    )
    assert gap.returncode == 0, gap.stderr
    gap_id = json.loads(gap.stdout)["id"]
    missing = run_cli("blueprint", "missing", "--lane", "knowledge")
    assert missing.returncode == 0, missing.stderr
    assert any(item["id"] == gap_id for item in json.loads(missing.stdout)["gaps"])
    assert run_cli("blueprint", "gap", "resolve", gap_id).returncode == 0
    assert json.loads(run_cli("blueprint", "gap", "reopen", gap_id).stdout)["status"] == "open"

    show = run_cli("blueprint", "show", "--stage", "use", "--view", "service")
    assert show.returncode == 0, show.stderr
    assert json.loads(show.stdout)["stages"][0]["stage"] == "use"

    unlinked = run_cli("blueprint", "node", "unlink", "use/voucher", "--slug", slug)
    assert unlinked.returncode == 0, unlinked.stderr
    assert json.loads(unlinked.stdout)["links"] == []
