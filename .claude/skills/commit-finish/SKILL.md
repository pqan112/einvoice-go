---
name: commit-finish
description: Finish a commit of the einvoice-go learning project. Use after a commit's implementation is done. Verifies, has docs-writer write docs, refreshes graphify and memorygraph, gives a commit message, then STOPS.
---

# commit-finish

Run the steps in order. Report each result faithfully. If anything fails, fix it or report it; never hide it.

1. Build and live check come from the `coder` report (green full check, pasted live output). Do not run the service or the build yourself, unless the code changed after that report. Skip the build only for commits with no Go code; say so.
2. Check the diff against the approved plan (`git status`, `git diff`, new files): all steps done, no scope creep. Gaps: send them to the same `coder` with `SendMessage`.
3. Run in parallel, in one script: the `reviewer` (review loop of `commit-start` step 6, max 2 fix rounds) and the agent `docs-writer` (prompt: commit number and title, approved plan summary, diff summary, coder report, my questions and decisions from this chat, NestJS commit hash, memorygraph available or not and the decisions/pitfalls to append under "Quyết định chờ lưu"). It writes `docs/lessons/commit-NN-<slug>.md`, the `docs/go/` topic doc and `docs/PLAN.md`. If the reviewer FAILs and the coder changes the code, send the change to the same `docs-writer` with `SendMessage`. Skim what it wrote (format in `.claude/rules/docs.md`).
4. `.venv/Scripts/graphify update .` (120s timeout; on timeout report it).
5. memorygraph (45s timeout each): store the key decisions (with why) and pitfalls, tags `einvoice-go` + `decision`/`pitfall`; link a new decision to the one it replaces with relationship type `REPLACES`. On timeout: write them under "Quyết định chờ lưu" in `docs/PLAN.md` (when memorygraph is known down, give them to `docs-writer` in step 3 instead).
6. Report:
   - what changed (files, grouped)
   - decisions + rejected alternatives
   - what to review (`file:line` pointers)
   - commit message written from the actual diff (rules in `.claude/rules/commit-workflow.md` "Commit message"); the working title in `references/commit-specs.md` is only a hint. Explain in one line why this message fits the code. If the diff should be two commits, give both messages and the `git add` paths for each.
7. **STOP.** Never run `git commit`. Do not start the next commit.
