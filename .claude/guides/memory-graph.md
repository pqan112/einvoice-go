# MemoryGraph decisions

MCP server `memorygraph` is the primary store for decisions, but not a hard dependency: when it is down, use `memorygraph-out/memories.json` and `docs/PLAN.md` (see `tools.md`). Every memory of this project has the tag `einvoice-go` plus a type tag (`decision`, `pitfall`, `lesson`).

- Before coding or planning: query tag `einvoice-go`. Never use memories marked `invalidated` or `superseded`; the newer active decision wins.
- When a decision changes: find the old memory, mark it `invalidated` or link new → old with `REPLACES` (there is no `SUPERSEDES` type: write "SUPERSEDES" in the relationship context), then save the new one.
- Timeouts (45s) and fallback: see `tools.md`.
- Never store secrets or personal data.
