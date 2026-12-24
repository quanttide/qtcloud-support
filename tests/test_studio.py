"""studio ↔ provider 对接契约：本机种子四栏位/问答内容经 provider 读写不丢字段。

studio 尚未删种子接接口（见 src/studio/ROADMAP.md），本组用真实 provider
验证 studio 现有数据能无损转成 provider 的 FAQ / 工单 + 日志，并读回一致；
provider 字段一旦漂移，这里先红。
"""

from __future__ import annotations

import json
import re
from pathlib import Path

import pytest

from conftest import ProviderClient, ticket_path

pytestmark = [pytest.mark.e2e, pytest.mark.contract]


def _load_json(path: Path) -> list[dict]:
    return json.loads(path.read_text(encoding="utf-8"))


def test_studio_solutions_roundtrip_as_provider_faqs(api: ProviderClient, repo_root: Path) -> None:
    solutions = _load_json(repo_root / "src/studio/assets/data/solutions.json")
    assert solutions

    for solution in solutions:
        slug = solution["id"]
        assert re.fullmatch(r"[a-z0-9][a-z0-9-]*", slug)
        created = api.post(
            "/faqs",
            json={
                "slug": slug,
                "question": solution["title"],
                "answer": solution["answer"],
                "basis": solution["scene"],
                "conditions": [],
            },
        )
        assert created.status_code == 201, created.text
        assert api.post(f"/faqs/{slug}/publish").status_code == 200

        read_back = api.get(f"/faqs/{slug}", token=None)
        assert read_back.status_code == 200
        faq = read_back.json()
        assert faq["slug"] == slug
        assert faq["question"] == solution["title"]
        assert faq["answer"] == solution["answer"]
        assert faq["basis"] == solution["scene"]
        assert faq["status"] == "在位"
        assert faq["published"] is True

    public_slugs = {item["slug"] for item in api.get("/faqs", token=None).json()}
    assert {s["id"] for s in solutions} <= public_slugs


def test_studio_cases_roundtrip_as_provider_tickets_and_logs(api: ProviderClient, repo_root: Path) -> None:
    cases = _load_json(repo_root / "src/studio/assets/data/cases.json")
    assert cases

    for case in cases:
        ticket = api.post("/tickets", json={"title": case["title"], "customer": case["customer"]})
        assert ticket.status_code == 201, ticket.text
        no = ticket.json()["no"]

        log = api.post(
            f"{ticket_path(no)}/logs",
            json={"asked": case["q"], "answered": case["a"], "basis": case["distill"]},
        )
        assert log.status_code == 201, log.text
        assert api.post(f"{ticket_path(no)}/close", json={"outcome": "已确认"}).status_code == 200

        detail = api.get(ticket_path(no)).json()
        assert detail["title"] == case["title"]
        assert detail["customer"] == case["customer"]
        assert detail["outcome"] == "已确认"
        assert len(detail["logs"]) == 1
        assert detail["logs"][0]["asked"] == case["q"]
        assert detail["logs"][0]["answered"] == case["a"]
        assert detail["logs"][0]["basis"] == case["distill"]
        assert detail["done"] is False

        assert api.post(f"{ticket_path(no)}/confirm").json()["done"] is True


def test_studio_model_required_fields_covered_by_provider_response(api: ProviderClient, repo_root: Path) -> None:
    """models.dart 的 Solution.fromJson 必填字段都能由 provider FAQ 映射产出。"""
    models = (repo_root / "src/studio/lib/data/models.dart").read_text(encoding="utf-8")
    solution_fields = set(re.findall(r"json\['(\w+)'\] as String", models.split("class SupportCase")[0]))
    assert solution_fields == {"id", "biz", "type", "title", "scene", "answer", "src"}

    created = api.post(
        "/faqs",
        json={"slug": "voucher-usage", "question": "代金券怎么用？", "answer": "下单时抵扣", "basis": "当期政策"},
    )
    assert created.status_code == 201
    faq = api.get("/faqs/voucher-usage", token=None).json()
    assert {"slug", "question", "answer", "basis"} <= set(faq)
    assert {"id", "title", "answer", "scene"} <= solution_fields
    assert faq["question"] and faq["answer"] and faq["basis"]
