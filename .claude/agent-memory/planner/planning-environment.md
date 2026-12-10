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
- Files copied from the Spring project (.githooks, scripts) can keep Spring constants: grep them for "spring" when planning a commit that touches them.
