---
name: commit-finish
description: Finish a commit of the einvoice-go learning project. Use automatically once the coder is done and the reviewer returned PASS (or a failed task is fixed and re-checked), or when the user says the commit is done. Verifies, writes docs, saves memorygraph, gives a commit message, then STOPS.
---

# commit-finish

Run the steps in order. Report each result faithfully; fix or report every failure, never hide it.

1. Build and live check come from the `coder` report (green full check, pasted live output). Do not run the build or service yourself unless code changed after that report. No Go code in this commit: skip the build and say so.
2. Check `git status`, `git diff` and new files against the approved plan (all steps done, no scope creep). Send gaps to the same `coder` (`SendMessage`). If code changed since the reviewer's PASS, rerun the `reviewer` (max 2 fix rounds) and wait for PASS. Never run it in parallel with the coder.
3. After PASS, in ONE parallel batch:
   - start `graphify update .` without waiting for it (fails or slow: say "graphify skipped");
   - write the docs: `docs/lessons/commit-NN-<slug>.md`; mark the commit `done` with its docs in `commit-specs.md`; sync `docs/PLAN.md` state and log (format: `.claude/rules/docs.md`); add my chat questions and decisions to the topic doc (the `coder` already wrote the `docs/go/` topic doc). If the coder changes code after a FAIL, update the docs to match;
   - memorygraph, best effort: store this commit's decisions and pitfalls with `store_memory`, one call after another (20s each; rules: `.claude/guides/memory-graph.md`). Failure or timeout: say "memorygraph skipped" and go on; `docs/lessons` already hold them. No retry queue.
4. Report: what changed (files, grouped); decisions and rejected alternatives; what to review (`file:line`); the commit message per `.claude/guides/commit-workflow.md` "Commit message" (one line, own code block).
5. **STOP.** The pre-commit hook runs graphify again at commit. Never run `git commit`. Do not start the next commit.
