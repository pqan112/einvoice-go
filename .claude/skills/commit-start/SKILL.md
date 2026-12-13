---
name: commit-start
description: Start a commit of the einvoice-go learning project. Use when the user says "start commit N", "continue", "next", "tiếp", "commit tiếp theo", or "bắt đầu commit N". Explains concept, NestJS comparison, architecture, files and plan BEFORE writing code.
---

# commit-start

1. ONE parallel batch (each call raced against its timeout, `.claude/guides/tools.md`): read `docs/PLAN.md` and set "Commit đang làm" to this commit; read `references/commit-specs.md`, `.claude/rules/architecture.md` and `.claude/rules/coding.md`. The `planner` searches memorygraph, not main.
2. Pick the commit. User names a number: use it. User says "next", "tiếp" or "commit tiếp theo": use the single commit in `docs/PLAN.md` "Commit tiếp theo" (its source of truth; never choose by table order, never ask which one). Only ask if that field is empty or the user's number is not `todo`. Find its row in `references/commit-specs.md` (titles are working titles; scope may change).
   - **Light path** for a small commit (docs, chore, config, one-file change, no new library): skip `planner` and `reviewer`. Write a short plan to `.claude/tmp/commit-NN-plan.md` yourself, teach it (step 5), implement after my go-ahead (main or `coder`), then `commit-finish`. Light path only when ALL hold (docs/chore/config/one-file, no new library, no new concept to teach); otherwise `planner`, without asking me.
3. Otherwise run agent `planner`. It reads graphify, memorygraph, docs and the matching NestJS commit, calls `go-researcher` when needed, writes `.claude/tmp/commit-NN-plan.md` (git-ignored) and returns the path, a short summary and open questions.
4. Check the plan against the chat: every decision I made must be in it. If not, append it under `## Decisions from chat`.
5. Teach the plan to me **before any code is written** (do not just paste the planner output), in this order:
   1. Concept (new terms in plain words)
   2. Why it matters + how NestJS did it
   3. Architecture (ASCII diagram)
   4. Files to create or change
   5. Step-by-step plan
   6. New dependencies + why (only if needed)
6. Wait for my go-ahead. Run agent `coder` with the plan path and check its report and the diff against the plan. Only after the coder reports done (never in parallel: it would read a diff that is still changing), run agent `reviewer` (prompt: plan path + coder report; it reads the diff and the coder's build result, and runs neither the build nor the service).
   - PASS: stop the loop.
   - FAIL: send the findings to the same coder (`SendMessage`), then ask the same reviewer to re-check (`SendMessage`). Max 2 fix rounds. Still FAIL after round 2: stop and show me the open findings.
   - Report deviations and open questions to me.
7. Run skill `commit-finish`.
