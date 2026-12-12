---
name: commit-start
description: Start a commit of the einvoice-go learning project. Use when the user says "start commit N", "continue", "next", "tiếp", or "bắt đầu commit N". Explains concept, NestJS comparison, architecture, files and plan BEFORE writing code.
---

# commit-start

1. Recall state. Send these calls in ONE parallel batch (each raced against its timeout, see `.claude/guides/tools.md`):
   - read `docs/PLAN.md`; set "Commit đang làm" to this commit;
   - `memorygraph` search with tag `einvoice-go` (45s);
   - if "Quyết định chờ lưu" in PLAN.md is not empty and memorygraph answered, save those decisions now.
2. Identify the commit in `references/commit-specs.md` (working titles; scope may be adjusted). If it is not the next unchecked one, ask me.
2a. **Light path** for a small commit (docs, chore, config, one-file change, no new library): skip `planner` and `reviewer`. Write the short plan to `.claude/tmp/commit-NN-plan.md` yourself, teach it (step 5), implement after my go-ahead (main or `coder`), then `commit-finish`. If unsure, ask me which path.
3. Otherwise run agent `planner` for this commit. It reads graphify, memorygraph, docs and the matching NestJS commit, calls `go-researcher` when needed, and writes the plan to `.claude/tmp/commit-NN-plan.md` (git-ignored). It returns the path, a short summary and open questions.
4. Check the plan against the conversation: decisions I made in chat must be in it; if not, append them to the plan file under `## Decisions from chat`.
5. Present the plan to me **before any code is written** (teach it; do not only paste the planner output):
   1. Concept (new terms explained in plain words)
   2. Why it matters + how NestJS did it
   3. Architecture (ASCII diagram)
   4. Files to create or change
   5. Step-by-step implementation plan (no tests until commits 53–54)
   6. New dependencies + why (only if needed)
6. Wait for my go-ahead. Before the coder, run `python .claude/hooks/coder_hints.py <plan-file>` (Jev suggests skills and rules for the coder; ~12s max). Exit 0: it appended `## Jev hints for coder`. Exit 2 (Jev down): say "jev skipped"; the planner's `### Hints for coder` section is the fallback (on the light path, write that section yourself). Then run agent `coder` with the plan file path (add every new decision and change I made in chat to the file first; the coder never sees the conversation). Check its report and the diff against the plan. Then run agent `reviewer` (prompt: plan file path, coder report; it reads the diff and the coder's build result; it runs neither the build nor the service). Review loop: PASS = stop, no more loop. FAIL = send the findings to the same coder with `SendMessage`, then ask the same reviewer to re-check with `SendMessage`; at most 2 fix rounds. Still FAIL after round 2 = stop and show me the open findings (never loop further). Report deviations and open questions to me.
7. When done, run the `commit-finish` skill.

## Language

Talk to the user in Vietnamese. Talk to subagents in English, short: key facts only, no filler (see `.claude/rules/language.md`). Summarize subagent reports in Vietnamese for the user.
