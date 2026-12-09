---
name: graphify
description: 'Use for any question about this codebase, its architecture, or file relationships when graphify-out/graph.json exists: query the knowledge graph first instead of grepping or reading source files. Also use to refresh the graph after code changes.'
---

# /graphify

The graph is already built at `graphify-out/graph.json`.

## Query

```
graphify query "<question>"            # broad context (BFS)
graphify query "<question>" --dfs      # trace a specific chain
graphify query "<question>" --budget N # cap answer at N tokens
graphify path "<A>" "<B>"              # shortest path between two nodes
graphify explain "<concept>"           # a node and its neighbors
graphify section "<heading>"           # text under a Markdown heading
```

- Run `graphify query` before the first grep or source read. Read raw files only for lines the graph already located.
- Answer only from graph output. Quote `source_location` when citing.
- No hits? The wording may not match node labels: see `references/query.md`.

## Update

```
graphify update .
```

- Run after modifying code. Re-extracts changed code files only (AST, no LLM).
- Intentionally deleted many files and the update refuses to shrink the graph: add `--force`.
- Changed docs or images, or the graph is missing: run `/graphify . --update` (or `/graphify .` for a first build) using the full skill at `~/.claude/skills/graphify/SKILL.md`.
