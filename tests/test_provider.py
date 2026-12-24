"""provider 数据面主链：骨架回查、工单闭环、FAQ 快慢路、蓝图派生。

studio / lite / cli 三条对接链都建立在这条主链上，先确保 provider 本身可用。
"""

from __future__ import annotations

import re
from pathlib import Path

import pytest

from conftest import TOKEN, USER, ProviderClient, ticket_path

pytestmark = pytest.mark.e2e

OUTCOMES = ["已确认", "超时", "客户不回", "转出"]


def _create_ticket(api: ProviderClient, title: str = "代金券怎么用", customer: str = "客户 H") -> dict:
    resp = api.post("/tickets", json={"title": title, "customer": customer})
    assert resp.status_code == 201, resp.text
    return resp.json()


def _create_published_faq(api: ProviderClient, slug: str, ticket_no: str) -> dict:
    resp = api.post(
        "/faqs",
        json={
            "slug": slug,
            "question": "代金券怎么用、怎么挣？",
            "answer": "下单时抵扣；获得路径见当期政策。",
            "conditions": [{"when": "券由活动发放", "answer": "仅限指定服务"}],
            "basis": "查了当期政策",
        },
    )
    assert resp.status_code == 201, resp.text
    resp = api.post(
        f"/faqs/{slug}/promote",
        json={"sources": [{"type": "工单日志", "ref": ticket_no, "at": "2026-12-24T10:00:00Z"}]},
    )
    assert resp.status_code == 200, resp.text
    resp = api.post(f"/faqs/{slug}/publish")
    assert resp.status_code == 200, resp.text
    return resp.json()


def test_skeleton_and_identity_lookup(api: ProviderClient, identity_stub, repo_root: Path) -> None:
    health = api.get("/healthz", token=None)
    assert health.status_code == 200
    assert health.text.strip() == "ok"

    version_file = (repo_root / "src/provider/internal/version/version.go").read_text(encoding="utf-8")
    expected_version = re.search(r'Version = "([^"]+)"', version_file).group(1)
    assert api.get("/version", token=None).json() == {"version": expected_version}

    unauth = api.get("/me", token=None)
    assert unauth.status_code == 401
    assert unauth.json()["error"]["code"] == "authorization_required"
    assert "WWW-Authenticate" in unauth.headers

    me = api.get("/me")
    assert me.status_code == 200
    assert me.json()["sub"] == USER["sub"]
    assert ("/qtcloud-auth/userinfo", f"Bearer {TOKEN}") in identity_stub.requests


def test_ticket_lifecycle_and_append_only_logs(api: ProviderClient) -> None:
    assert api.post("/tickets", json={"title": "无令牌", "customer": "客户 H"}, token=None).status_code == 401

    created = _create_ticket(api, title="代金券怎么用", customer="客户 H")
    no = created["no"]
    assert re.fullmatch(r"\d{4}-\d{2}-\d{2}#[1-9]\d*", no)
    assert created["status"] == "待应答"
    assert created["outcome"] is None
    assert created["done"] is False

    listed = api.get("/tickets")
    assert listed.status_code == 200
    assert any(item["no"] == no for item in listed.json())

    detail = api.get(ticket_path(no))
    assert detail.status_code == 200
    assert detail.json()["logs"] == []

    log = api.post(
        f"{ticket_path(no)}/logs",
        json={"asked": "券怎么用？", "answered": "下单时抵扣", "basis": "当期政策"},
    )
    assert log.status_code == 201
    assert log.json()["seq"] == 1
    assert log.json()["confirmed"] is False

    detail = api.get(ticket_path(no)).json()
    assert detail["status"] == "已应答"
    assert detail["logs"][0]["asked"] == "券怎么用？"
    assert detail["logs"][0]["answered"] == "下单时抵扣"
    assert detail["logs"][0]["basis"] == "当期政策"
    assert detail["done"] is False

    bad = api.post(f"{ticket_path(no)}/close", json={"outcome": "失败"})
    assert bad.status_code == 400
    assert bad.json()["error"]["code"] == "invalid_argument"

    closed = api.post(f"{ticket_path(no)}/close", json={"outcome": "已确认"})
    assert closed.status_code == 200
    assert closed.json()["outcome"] == "已确认"
    assert closed.json()["done"] is False  # 办完 ⇔ 有经客户确认的日志

    confirmed = api.post(f"{ticket_path(no)}/confirm")
    assert confirmed.status_code == 200
    assert confirmed.json()["logs"][-1]["confirmed"] is True
    assert confirmed.json()["done"] is True

    # 日志只增不改：服务端不给 UPDATE / DELETE 路径
    assert api.put(f"{ticket_path(no)}/logs/1", json={"answered": "改"}).status_code == 404
    assert api.delete(f"{ticket_path(no)}/logs/1").status_code == 404

    declined = _create_ticket(api, title="不需要了", customer="客户 W")
    resp = api.post(f"{ticket_path(declined['no'])}/decline")
    assert resp.status_code == 200
    assert resp.json()["outcome"] == "客户不回"
    assert OUTCOMES == ["已确认", "超时", "客户不回", "转出"]


def test_faqs_fast_slow_paths_and_single_active(api: ProviderClient) -> None:
    ticket = _create_ticket(api)
    slug = "voucher-how-to-use"

    created = api.post(
        "/faqs",
        json={
            "slug": slug,
            "question": "代金券怎么用、怎么挣？",
            "answer": "下单时抵扣；获得路径见当期政策。",
            "conditions": [{"when": "券由活动发放", "answer": "仅限指定服务"}],
            "basis": "查了当期政策",
        },
    )
    assert created.status_code == 201
    assert created.json()["confidence"] == "未确认"
    assert created.json()["published"] is False
    assert created.json()["version"] == 1
    assert api.get("/faqs", token=None).json() == []  # 对外只出已上架
    assert any(item["slug"] == slug for item in api.get("/faqs?include=all").json())

    promoted = api.post(
        f"/faqs/{slug}/promote",
        json={"sources": [{"type": "工单日志", "ref": ticket["no"], "at": "2026-12-24T10:00:00Z"}]},
    )
    assert promoted.status_code == 200
    assert promoted.json()["confidence"] == "已确认"
    assert promoted.json()["sources"][0]["ref"] == ticket["no"]

    published = api.post(f"/faqs/{slug}/publish")
    assert published.status_code == 200
    assert published.json()["published"] is True
    assert published.json()["published_at"]
    public = api.get("/faqs", token=None)
    assert [item["slug"] for item in public.json()] == [slug]
    assert api.get(f"/faqs/{slug}", token=None).json()["conditions"][0]["when"] == "券由活动发放"

    revised = api.put(f"/faqs/{slug}", json={"question": "代金券怎么用？", "answer": "下单时直接抵扣"})
    assert revised.status_code == 200
    assert revised.json()["version"] == 2
    assert revised.json()["status"] == "在位"
    assert api.get(f"/faqs/{slug}", token=None).json()["answer"] == "下单时直接抵扣"

    assert api.post(f"/faqs/{slug}/unpublish").status_code == 200
    assert api.get("/faqs", token=None).json() == []


def test_blueprint_derived_view_links_faq_ticket_and_gap(api: ProviderClient) -> None:
    ticket = _create_ticket(api)
    slug = "voucher-usage"
    faq = _create_published_faq(api, slug, ticket["no"])

    assert api.post("/blueprint/stages", json={"stage": "use", "title": "使用", "order": 3}).status_code == 201
    assert (
        api.post(
            "/blueprint/nodes",
            json={"node": "use/voucher", "stage": "use", "lane": "backstage", "links": [slug]},
        ).status_code
        == 201
    )
    gap = api.post(
        "/blueprint/gaps",
        json={"node": "use/voucher", "lane": "support", "kind": "知识", "question": "活动券规则未覆盖"},
    )
    assert gap.status_code == 201
    gap_id = gap.json()["id"]

    blueprint = api.get("/blueprint", token=None)
    assert blueprint.status_code == 200
    body = blueprint.json()
    assert body["lanes"] == ["customer", "frontstage", "backstage", "support"]
    assert [s["stage"] for s in body["stages"]] == ["use"]
    node = next(n for n in body["nodes"] if n["node"] == "use/voucher")
    assert node["faqs"][0]["slug"] == faq["slug"]
    assert node["faqs"][0]["confidence"] == "已确认"
    assert ticket["no"] in node["tickets"]
    assert any(g["id"] == gap_id for g in node["gaps"])

    assert api.get("/blueprint/stages/use", token=None).status_code == 200
    node_detail = api.get("/blueprint/nodes/use/voucher", token=None)
    assert node_detail.status_code == 200
    assert node_detail.json()["node"] == "use/voucher"
    assert any(item["id"] == gap_id for item in api.get("/blueprint/missing", token=None).json()["gaps"])

    journey = api.get("/blueprint?view=journey", token=None).json()
    assert journey["nodes"] == []  # backstage 在可见线下，客户视图不出现
    assert journey["gaps"] == []


def test_full_chain_ticket_to_blueprint(api: ProviderClient) -> None:
    """本地 file 驱动一条完整链：提交 → 落日志 → 收格 → 确认 → 入档 → 背书 → 上架 → 蓝图读到。"""
    ticket = _create_ticket(api, title="代金券怎么用", customer="客户 H")
    no = ticket["no"]
    path = ticket_path(no)

    log = api.post(
        f"{path}/logs",
        json={"asked": "代金券怎么用？", "answered": "下单时抵扣。", "basis": "查了当期政策"},
    )
    assert log.status_code == 201, log.text
    assert log.json()["seq"] == 1
    assert log.json()["confirmed"] is False

    closed = api.post(f"{path}/close", json={"outcome": "已确认"})
    assert closed.status_code == 200, closed.text
    assert closed.json()["status"] == "已结束"
    assert closed.json()["outcome"] == "已确认"
    assert closed.json()["done"] is False  # 收格不等于办完：还没有确认过的日志

    confirmed = api.post(f"{path}/confirm")
    assert confirmed.status_code == 200, confirmed.text
    assert confirmed.json()["done"] is True
    assert confirmed.json()["logs"][-1]["confirmed"] is True
    assert confirmed.json()["outcome"] == "已确认"

    slug = "voucher-usage-chain"
    created = api.post(
        "/faqs",
        json={
            "slug": slug,
            "question": "代金券怎么用？",
            "answer": "下单时抵扣。",
            "conditions": [],
            "basis": "查了当期政策",
            "sources": [{"type": "工单日志", "ref": no, "at": log.json()["at"]}],
        },
    )
    assert created.status_code == 201, created.text
    promoted = api.post(
        f"/faqs/{slug}/promote",
        json={"sources": [{"type": "工单日志", "ref": no, "at": log.json()["at"]}]},
    )
    assert promoted.status_code == 200, promoted.text
    assert promoted.json()["confidence"] == "已确认"
    assert api.post(f"/faqs/{slug}/publish").status_code == 200

    assert api.post("/blueprint/stages", json={"stage": "use", "title": "使用", "order": 1}).status_code == 201
    assert (
        api.post(
            "/blueprint/nodes",
            json={"node": "use/voucher-chain", "stage": "use", "lane": "backstage", "links": [slug]},
        ).status_code
        == 201
    )

    node = api.get("/blueprint/nodes/use/voucher-chain", token=None)
    assert node.status_code == 200, node.text
    body = node.json()
    assert [item["slug"] for item in body["faqs"]] == [slug]
    assert body["faqs"][0]["confidence"] == "已确认"
    assert no in body["tickets"]
