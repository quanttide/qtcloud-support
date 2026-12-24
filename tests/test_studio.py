"""studio ↔ provider 对接契约：studio 客户端发出的写面形状经 provider 落盘并读回不丢字段。

studio 已删本机种子接 provider 接口（见 src/studio/ROADMAP.md），本组用真实 provider
验证 Dart 客户端对应的 FAQ / 工单 + 日志写入形状与读面字段一致；provider 字段一旦漂移，
这里先红。
"""

from __future__ import annotations

import re
from pathlib import Path

import pytest

from conftest import ProviderClient, ticket_path

pytestmark = [pytest.mark.e2e, pytest.mark.contract]


def test_studio_faq_roundtrip_as_provider_faqs(api: ProviderClient, repo_root: Path) -> None:
    """Faq.toWriteJson 的形状：快路入档 → 上架 → 公开读回。"""
    slug = "voucher-how-to-use"
    payload = {
        "slug": slug,
        "question": "代金券怎么用？",
        "answer": "下单时抵扣",
        "conditions": [{"when": "活动券", "answer": "仅限指定服务"}],
        "basis": "当期政策",
        "sources": [],
    }
    created = api.post("/faqs", json=payload)
    assert created.status_code == 201, created.text
    assert api.post(f"/faqs/{slug}/publish").status_code == 200

    read_back = api.get(f"/faqs/{slug}", token=None)
    assert read_back.status_code == 200
    faq = read_back.json()
    assert faq["slug"] == slug
    assert faq["question"] == payload["question"]
    assert faq["answer"] == payload["answer"]
    assert faq["conditions"] == payload["conditions"]
    assert faq["basis"] == payload["basis"]
    assert faq["status"] == "在位"
    assert faq["confidence"] == "未确认"
    assert faq["published"] is True

    public_slugs = {item["slug"] for item in api.get("/faqs", token=None).json()}
    assert slug in public_slugs


def test_studio_ticket_roundtrip_as_provider_ticket_and_logs(api: ProviderClient) -> None:
    """submitTicket + appendLog + close + confirm 的形状与读回一致。"""
    ticket = api.post(
        "/tickets",
        json={"title": "代金券怎么用", "customer": "客户 H", "submitted_by": "内部-01"},
    )
    assert ticket.status_code == 201, ticket.text
    no = ticket.json()["no"]

    log = api.post(
        f"{ticket_path(no)}/logs",
        json={
            "asked": "收到券后问两件事：券怎么用、能否指定对接人？",
            "answered": "下单时抵扣；对接人由平台指派。",
            "basis": "查了当期政策。",
        },
    )
    assert log.status_code == 201, log.text
    assert api.post(f"{ticket_path(no)}/close", json={"outcome": "已确认"}).status_code == 200

    detail = api.get(ticket_path(no)).json()
    assert detail["title"] == "代金券怎么用"
    assert detail["customer"] == "客户 H"
    assert detail["submitted_by"] == "内部-01"
    assert detail["outcome"] == "已确认"
    assert detail["done"] is False
    assert len(detail["logs"]) == 1
    assert detail["logs"][0]["asked"] == "收到券后问两件事：券怎么用、能否指定对接人？"
    assert detail["logs"][0]["answered"] == "下单时抵扣；对接人由平台指派。"
    assert detail["logs"][0]["basis"] == "查了当期政策。"

    assert api.post(f"{ticket_path(no)}/confirm").json()["done"] is True


def test_studio_dart_client_matches_provider_contract(repo_root: Path) -> None:
    """Dart 客户端的路径与字段与 provider 契约同步，不改出第二套字段名。"""
    client = (repo_root / "src/studio/lib/api/provider_client.dart").read_text(encoding="utf-8")
    models = (repo_root / "src/studio/lib/data/models.dart").read_text(encoding="utf-8")

    for segment in ("['tickets']", "['faqs']", "['blueprint']", "'include': 'all'", "'submitted_by'", "'corrects'"):
        assert segment in client
    for field in ("slug", "question", "answer", "conditions", "basis", "sources", "confidence", "published", "usage_count"):
        assert f"json['{field}']" in models
    assert "json['asked']" in models
    assert "json['answered']" in models
    assert re.search(r"url\.pathSegments|pathSegments", client)
