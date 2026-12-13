---
name: graphify
description: 'Use for any question about this codebase, its architecture, or file relationships when graphify-out/graph.json exists: query the knowledge graph first instead of grepping or reading source files. `graphify update .` runs only in commit-finish and the pre-commit hook, never on its own.'
---

# /graphify

The graph is built at `graphify-out/graph.json`.

## Query

```
.venv/Scripts/graphify query "<question>"            # broad context (BFS)
.venv/Scripts/graphify query "<question>" --dfs      # trace one chain
.venv/Scripts/graphify query "<question>" --budget N # cap answer at N tokens
.venv/Scripts/graphify path "<A>" "<B>"              # shortest path between two nodes
.venv/Scripts/graphify explain "<concept>"           # a node and its neighbors
.venv/Scripts/graphify section "<heading>"           # text under a Markdown heading
```

- Run `graphify query` before the first grep or source read; read raw files only for lines the graph located.
- Answer only from graph output and quote `source_location` when citing.
- No hits: the words may not match node labels, see `references/query.md`.

## Update

`.venv/Scripts/graphify update .` re-extracts changed code files (AST, no LLM). Run it only in `commit-finish` before writing docs; the pre-commit hook runs it again at commit.

- Many files deleted on purpose and the update refuses to shrink the graph: add `--force`.
- Docs or images changed, or no graph yet: run `/graphify . --update` (first build: `/graphify .`) with the full skill at `~/.claude/skills/graphify/SKILL.md`.
