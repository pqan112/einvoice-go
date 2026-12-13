---
name: working-tree-scope-leak
description: Coder work from earlier commits can sit uncommitted in the same tree and leak into the next commit's diff; check every changed file against the plan's Files list
metadata:
  type: feedback
---

Review the whole `git status`, not only the files named in the plan. Unrelated uncommitted work (e.g. a Makefile target plus a new script from an earlier task) is still in the working tree and gets committed with the current commit unless the user stages selectively.

**Why:** commit 19 review found a `doctor` Makefile target and `scripts/doctor.ps1` outside the plan's Files list. The coder reported them as "known, not part of this commit", but a plain `git add` would still include them.

**How to apply:** compare each modified or untracked path with the plan's "Files" section. Anything extra is a scope finding with the fix "stage selectively or split into its own commit". Also check stale status lines the main session edits, such as "Commit tiếp theo" in `docs/PLAN.md`.
