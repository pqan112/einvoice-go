---
name: planning-environment
description: How memorygraph/graphify behave for planner runs in einvoice-go (fallbacks that worked)
metadata:
  type: reference
---

- memorygraph MCP not connected (2026-12-09, twice): fallback `memorygraph-out/memories.json` holds only einvoice-spring memories; cause found 2026-12-10: `.githooks/filter-memories.py` had PROJECT_TAG "einvoice-spring" (fixed in commit 05 plan). Real einvoice-go decisions are under "Quyết định chờ lưu" in docs/PLAN.md.
- graphify graph is small early on (docs/rules only); a query may return a few nodes. Read files directly after it.
- Sister-project docs `D:/workspace/einvoice-spring-boot/docs/spring/` and `docs/lessons/` give a good section skeleton for the same commit number.
- Docs: the coder writes the `docs/go/` topic doc (needs real outputs); the main session writes `docs/lessons/` and `docs/PLAN.md`.
- Version check without a researcher: `curl https://proxy.golang.org/<module>/@latest` and `go.dev/dl/?mode=json`.
- Some roadmap commits (e.g. 06 commit-msg hook) were already copied whole in commit 01: check `git log -- <path>` first; the diff may be docs only, so the message type changes.
- `python -m unittest .githooks/x.py` fails (dot folder, "Empty module name"): run the test file directly.
- Files copied from the Spring project (.githooks, scripts) can keep Spring constants: grep them for "spring" when planning a commit that touches them.
- Verified 2026-12-10: caarlos0/env/v11 v11.4.2 (no .env loading), validator/v10 v10.30.6, godotenv v1.5.1 (latest, feature complete). memorygraph MCP still absent in planner runs.
- `go run` and air run from the repo root: any relative path (e.g. per-service .env) is relative to the root, not the service folder.
