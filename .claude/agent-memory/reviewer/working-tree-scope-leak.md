---
name: working-tree-scope-leak
description: Coder work from earlier commits can sit uncommitted in the same tree and leak into the next commit's diff; check every changed file against the plan's Files list
metadata:
  type: feedback
---

Review the whole `git status`, not only the files named in the plan. Unrelated uncommitted work (e.g. a Makefile target plus a new script from an earlier task) is still in the working tree and gets committed with the current commit unless the user stages selectively.

**Why:** a file the coder calls "known, not part of this commit" is still committed by a plain `git add`.

**How to apply:** compare each modified or untracked path with the plan's "Files" section. Anything extra is a scope finding with the fix "stage selectively or split into its own commit". Also check stale status lines the main session edits, such as "Commit tiếp theo" in `docs/PLAN.md`.
