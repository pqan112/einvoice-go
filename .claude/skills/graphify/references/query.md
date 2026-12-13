# graphify reference: query, path, explain

Load this when the user asks a question against an existing graph, or runs `/graphify path` or `/graphify explain`. The core's query stub points here for the full traversal flow. These flows use the `.venv/Scripts/graphify` CLI.

Two traversal modes - choose based on the question:

| Mode          | Flag     | Best for                                                           |
| ------------- | -------- | ------------------------------------------------------------------ |
| BFS (default) | _(none)_ | "What is X connected to?" - broad context, nearest neighbors first |
| DFS           | `--dfs`  | "How does X reach Y?" - trace a specific chain or dependency path  |

Needs `graphify-out/graph.json` (built by the pre-commit hook or `graphify update .`); if it is missing, stop and tell the user.

### Step 0 — Choose the query words

`graphify query` matches node labels by case-folded substring + IDF: no stemming, no synonyms, no cross-language match. Names in code and in the plan can differ (repo / repository / store), so one word may miss.

1. First call: ONE `graphify query` with about 4 English words for the same concept (synonyms and word forms, e.g. `invoice repo repository store`). Never more than 12 words: extra words add noise. Nodes that match any word are returned, so one call covers all of them.
2. 0 hits: retry once with about 4 other words (other synonyms, or words seen in file names or `graphify-out/GRAPH_REPORT.md`). Do not invent words and do not loop.
3. Still 0 hits: Grep/Read directly and say "graphify: no hits".

### Step 1 — Traversal

Use the words from Step 0 as `QUESTION` below. The original user question is kept only for `save-result` at the end.

```bash
.venv/Scripts/graphify query "QUESTION"
# or: .venv/Scripts/graphify query "QUESTION" --dfs --budget 3000
```

Answer using **only** what the graph contains. Quote `source_location` when citing a specific fact. If the graph lacks enough information, say so - do not hallucinate edges.

**Bypass check (hub/bridge questions only, #4426).** If the question is about why a node bridges communities or has unusually many edges (a hub/god node), the neighbour listing above only shows code that already has an edge to it — it cannot show code that does the hub's job without ever calling it. Before finalizing the answer: pick one or two literal, distinctive things the hub does (a hard-coded constant it wraps, a specific string it returns, the exact computation in its body), then grep the corpus for that literal text in files that have **no edge** to the hub node in the subgraph above. Report any hits separately, labeled "Bypasses", distinct from the normal neighbour list — each is a file that reimplements the hub instead of using it. Also check whether the hub's own community label names a different node: a shared utility is often clustered into its heaviest consumer's community, so the label can read as if that consumer were the bridge. If so, say so plainly in the answer rather than letting the label stand unquestioned.

After writing the answer, save it back into the graph so it improves future queries. Include the query words inside the `--answer` text so the next `--update` records them:

```bash
.venv/Scripts/graphify save-result --question "ORIGINAL_QUESTION" --answer "ANSWER" --type query --nodes NODE1 NODE2
```

Replace `ORIGINAL_QUESTION` with the user's verbatim question, `ANSWER` with your full answer text (containing the query words used), `NODE1 NODE2` with the list of node labels you cited. This closes the feedback loop: the next `--update` will extract this Q&A as a node in the graph.

**Work memory (self-improving loop).** Add an `--outcome` so future sessions learn from this one — append `--outcome useful|dead_end|corrected` to the `save-result` command (and `--correction "the right answer"` when correcting):

- `useful` — the cited nodes answered the question well (they become _preferred sources_).
- `dead_end` — the question/path led nowhere; don't re-derive it next time.
- `corrected` — the saved answer was wrong; `--correction` records what was right.

At the **start** of graph work, refresh and read the lessons: run `.venv/Scripts/graphify reflect --if-stale` (cheap, deterministic, no LLM; `--if-stale` makes it a no-op when `LESSONS.md` is already newer than every input, e.g. when the git hook just refreshed it), then read `graphify-out/reflections/LESSONS.md`. It lists **preferred sources** (start there), **known dead ends** (skip them), and prior **corrections**. Running `reflect` yourself keeps the lessons current even without the git hook installed; if the post-commit hook _is_ installed, `--if-stale` means your session-start run costs almost nothing.

---

## For /graphify path

Find the shortest path between two named concepts in the graph:

```bash
.venv/Scripts/graphify path "NODE_A" "NODE_B"
```

Replace `NODE_A` and `NODE_B` with the actual concept names from the user. Then explain the path in plain language - what each hop means, why it's significant.

After writing the explanation, save it back:

```bash
.venv/Scripts/graphify save-result --question "Path from NODE_A to NODE_B" --answer "ANSWER" --type path_query --nodes NODE_A NODE_B
```

---

## For /graphify explain

Give a plain-language explanation of a single node - everything connected to it:

```bash
.venv/Scripts/graphify explain "NODE_NAME"
```

Replace `NODE_NAME` with the concept the user asked about. Then write a 3-5 sentence explanation of what this node is, what it connects to, and why those connections are significant. Use the source locations as citations.

After writing the explanation, save it back:

```bash
.venv/Scripts/graphify save-result --question "Explain NODE_NAME" --answer "ANSWER" --type explain --nodes NODE_NAME
```
