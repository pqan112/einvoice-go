---
name: commit-finish
description: Finish a commit of the einvoice-go learning project. Use after a commit's implementation is done. Verifies, writes docs, saves memorygraph, gives a commit message, then STOPS.
---

# commit-finish

Run the steps in order. Report each result faithfully. If anything fails, fix it or report it; never hide it.

1. Build and live check come from the `coder` report (green full check, pasted live output). Do not run the service or the build yourself, unless the code changed after that report. Skip the build only for commits with no Go code; say so.
2. Check the diff against the approved plan (`git status`, `git diff`, new files): all steps done, no scope creep. Gaps: send them to the same `coder` with `SendMessage`.
3. The `reviewer` already ran in `commit-start` step 6; rerun it (same loop, max 2 fix rounds) only if code changed since its PASS. The `docs/go/` topic doc is written by the `coder` as part of the plan. Meanwhile the main session writes `docs/lessons/commit-NN-<slug>.md` and updates `docs/PLAN.md` (format in `.claude/rules/docs.md`), adding my questions and decisions from this chat to the topic doc. If the reviewer FAILs and the coder changes the code, update the docs to match.
4. memorygraph (45s timeout each; send all `store` calls in ONE parallel batch, then the `REPLACES` links, which need the new ids): store the key decisions (with why) and pitfalls, tags `einvoice-go` + `decision`/`pitfall`; link a new decision to the one it replaces with relationship type `REPLACES`. On timeout: write them under "Quyết định chờ lưu" in `docs/PLAN.md` (when memorygraph is known down, write them there in step 3 instead).
5. Report:
   - what changed (files, grouped)
   - decisions + rejected alternatives
   - what to review (`file:line` pointers)
   - commit message written from the actual diff (rules in `.claude/guides/commit-workflow.md` "Commit message"); the working title in `references/commit-specs.md` is only a hint. Explain in one line why this message fits the code. If the diff should be two commits, give both messages and the `git add` paths for each.
6. **STOP.** (graphify is refreshed by the pre-commit hook; do not run `graphify update .` here.) Never run `git commit`. Do not start the next commit.

## Language

Talk to the user in Vietnamese. Talk to subagents in English, short: key facts only, no filler (see `.claude/rules/language.md`). Summarize subagent reports in Vietnamese for the user.
