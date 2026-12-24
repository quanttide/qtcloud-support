"""lite ↔ provider 对接契约：种子七字段与 provider 工单 + 日志逐字段对齐，
以及 lite 只读视图依赖的公开读口（/faqs、/blueprint）对外口径。
"""

from __future__ import annotations

import ast
import re
from pathlib import Path
from typing import Any

import pytest

from conftest import ProviderClient, ticket_path

pytestmark = [pytest.mark.e2e, pytest.mark.contract]

TICKET_FIELDS = {"no", "title", "customer", "asked", "answered", "basis", "outcome"}
OUTCOMES = ["已确认", "超时", "客户不回", "转出"]


def _parse_lite_seed(path: Path) -> tuple[list[dict[str, Any]], list[str]]:
    """从 tickets.ts 读脱敏种子与四格结局，不依赖 Node 工具链。"""
    text = path.read_text(encoding="utf-8")
    outcomes_block = re.search(r"export const outcomes: Outcome\[\] = (\[[^\]]*\])", text).group(1)
    outcomes = ast.literal_eval(outcomes_block)
    array = text[text.index("export const tickets: Ticket[] =") :]
    blocks = re.findall(r"\{[^{}]*\}", array, re.S)
    tickets = [ast.literal_eval(re.sub(r"([a-zA-Z_]\w*)\s*:", r'"\1":', block)) for block in blocks]
    return tickets, outcomes


def test_lite_seed_tickets_roundtrip_with_provider(api: ProviderClient, repo_root: Path) -> None:
    seed, outcomes = _parse_lite_seed(repo_root / "src/lite/src/data/tickets.ts")
    assert seed
    assert outcomes == OUTCOMES

    for expected in seed:
        assert set(expected) == TICKET_FIELDS
        assert expected["outcome"] in outcomes

        created = api.post("/tickets", json={"title": expected["title"], "customer": expected["customer"]})
        assert created.status_code == 201, created.text
        no = created.json()["no"]

        log = api.post(
            f"{ticket_path(no)}/logs",
            json={
                "asked": expected["asked"],
                "answered": expected["answered"],
                "basis": expected["basis"],
                "outcome": expected["outcome"],
            },
        )
        assert log.status_code == 201, log.text
        assert api.post(f"{ticket_path(no)}/close", json={"outcome": expected["outcome"]}).status_code == 200

        detail = api.get(ticket_path(no)).json()
        log0 = detail["logs"][0]
        actual = {
            "no": detail["no"],
            "title": detail["title"],
            "customer": detail["customer"],
            "asked": log0["asked"],
            "answered": log0["answered"],
            "basis": log0["basis"],
            "outcome": detail["outcome"],
        }
        # 种子里的 no 是案例序号；provider 按当日发号，其余七字段须逐字一致
        assert re.fullmatch(r"\d{4}-\d{2}-\d{2}#[1-9]\d*", actual["no"])
        assert {k: v for k, v in actual.items() if k != "no"} == {
            k: v for k, v in expected.items() if k != "no"
        }
        assert detail["done"] is False  # 未确认的登记不计完成

        assert api.post(f"{ticket_path(no)}/confirm").json()["done"] is True


def test_lite_public_read_views_are_unauthenticated_and_filtered(api: ProviderClient) -> None:
    """lite 只读公开口径：只出在位且已上架 FAQ，蓝图派生视图免鉴权可读。"""
    ticket = api.post("/tickets", json={"title": "代金券怎么用", "customer": "客户 H"}).json()
    no = ticket["no"]

    for slug, publish in [("voucher-usage", True), ("draft-answer", False)]:
        assert (
            api.post(
                "/faqs",
                json={"slug": slug, "question": "代金券怎么用？", "answer": "下单时抵扣", "basis": "当期政策"},
            ).status_code
            == 201
        )
        assert (
            api.post(
                f"/faqs/{slug}/promote",
                json={"sources": [{"type": "工单日志", "ref": no, "at": "2026-12-24T10:00:00Z"}]},
            ).status_code
            == 200
        )
        if publish:
            assert api.post(f"/faqs/{slug}/publish").status_code == 200

    public_faqs = api.get("/faqs", token=None)
    assert public_faqs.status_code == 200
    assert [item["slug"] for item in public_faqs.json()] == ["voucher-usage"]
    assert api.get("/faqs/voucher-usage", token=None).json()["published"] is True

    assert api.post("/blueprint/stages", json={"stage": "use", "title": "使用", "order": 3}).status_code == 201
    assert (
        api.post(
            "/blueprint/nodes",
            json={"node": "use/voucher", "stage": "use", "lane": "frontstage", "links": ["voucher-usage"]},
        ).status_code
        == 201
    )
    gap = api.post(
        "/blueprint/gaps",
        json={"node": "use/voucher", "lane": "support", "kind": "知识", "question": "活动券规则未覆盖"},
    )
    assert gap.status_code == 201

    for path in ["/blueprint", "/blueprint/missing", "/blueprint/stages/use", "/blueprint/nodes/use/voucher"]:
        assert api.get(path, token=None).status_code == 200, path

    node = api.get("/blueprint/nodes/use/voucher", token=None).json()
    assert [f["slug"] for f in node["faqs"]] == ["voucher-usage"]
    assert node["tickets"] == [no]
