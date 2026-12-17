---
name: planning-environment
description: How memorygraph/graphify behave for planner runs in einvoice-go (fallbacks that worked)
metadata:
  type: reference
---

- graphify graph is small early on (docs/rules only); a query may return a few nodes. Read files directly after it.
- Docs: the coder writes the `docs/go/` topic doc (needs real outputs); the main session writes `docs/lessons/` and `docs/PLAN.md`.
- Version check without a researcher: `curl https://proxy.golang.org/<module>/@latest` and `go.dev/dl/?mode=json`.
- Some roadmap commits (e.g. 06 commit-msg hook) were already copied whole in commit 01: check `git log -- <path>` first; the diff may be docs only, so the message type changes.
- `python -m unittest .githooks/x.py` fails (dot folder, "Empty module name"): run the test file directly.
- Verified 2026-12-10: caarlos0/env/v11 v11.4.2 (no .env loading), validator/v10 v10.30.6, godotenv v1.5.1 (latest, feature complete).
- Verify lib behaviour offline: scratch module in scratchpad with `GOFLAGS=-mod=mod GOPROXY=off` uses the module cache (go mod tidy errors about testify are harmless). Verified 2026-12-10: env v11 parses embedded structs and `*url.URL`; validator dives into embedded structs.
- Versions without a researcher also via npm: `curl https://registry.npmjs.org/<pkg>/latest` (e.g. swagger-ui-dist 5.36.0 on 2026-12-10).
- Library-choice commits: check the choice against later roadmap rows (commit-specs.md). A framework-ish lib (e.g. huma) can take over later lessons (12 envelope, 13 problem+json, 18a Gin). Rejected huma/swaggo in commit 09 plan for this reason.
- NestJS commits sometimes hold bugs fixed one commit later (e.g. ae9b3e5 `if (isDev) return` inverted, fixed f57f2d4): read the next NestJS commit's stat too.
- `go run` and air run from the repo root: any relative path (e.g. per-service .env) is relative to the root, not the service folder.
- Swagger UI multi-spec dropdown (`urls`) needs the Topbar: `swagger-ui-standalone-preset.js` + `layout: "StandaloneLayout"` (bundle alone = BaseLayout, ignores `urls`). Config docs: raw.githubusercontent.com/swagger-api/swagger-ui/v<ver>/docs/usage/configuration.md.
- Roadmap commits whose NestJS counterpart is a tiny fix (e.g. f57f2d4) need a Go-specific scope taken from the commit-specs Notes column.
- Verified 2026-12-12 (go1.27): ServeMux `GET /api/invoices/{id}` beats prefix `/api/invoices/` without conflict panic; `r.PathValue` decodes `%2F` to `/`, so escape ids with `url.PathEscape` before `URL.JoinPath`. Quick stdlib checks: scratch module + `go run`, no researcher.
- memorygraph: planner searches by topic tag (best effort, see `.claude/guides/memory-graph.md`); nothing was stored before 2026-12-13, so early searches return nothing.
- Verified 2026-12-13: swagger-client 3.39 resolves a relative OpenAPI `servers` url against the spec URL (`buildOas3UrlWithContext`) and trims trailing "/". Check JS libs by curl of unpkg source (`unpkg.com/<pkg>@<ver>/es/...`).
- `libs/invoiceapi.Client` is the HTTP client type: contract structs need other names (e.g. ClientInfo).
- Roadmap titles can be stale vs what earlier commits already built (commit 24 "problem+json": envelope already mapped 404/400/409 in 20n/22). Diff the spec row against code first; RFC 9457 sec 4 says it does "not replace existing domain-specific formats".
- Caveman output elision hides Bash output of `cat`/`sed`; use Read on exact files instead.
