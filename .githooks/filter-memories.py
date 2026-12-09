"""Filter a memorygraph JSON export down to this project's memories.

Usage: filter-memories.py <export.json>   (file is rewritten in place)
Keeps memories tagged "einvoice-go", drops relationships with a dropped end,
drops the volatile "export_date" field, recounts. Stdlib only.
"""

import json
import sys
from pathlib import Path
from typing import Any

PROJECT_TAG = "einvoice-spring"

type Json = dict[str, Any]


def filter_export(export: Json) -> Json:
    memories: list[Json] = [m for m in export.get("memories", []) if PROJECT_TAG in m.get("tags", [])]
    kept_ids = {m["id"] for m in memories}
    relationships: list[Json] = [
        r
        for r in export.get("relationships", [])
        if r["from_memory_id"] in kept_ids and r["to_memory_id"] in kept_ids
    ]
    filtered = {k: v for k, v in export.items() if k != "export_date"}
    filtered["memories"] = memories
    filtered["relationships"] = relationships
    filtered["memory_count"] = len(memories)
    filtered["relationship_count"] = len(relationships)
    return filtered


def main(path: Path) -> None:
    export: Json = json.loads(path.read_text(encoding="utf-8"))
    filtered = filter_export(export)
    path.write_text(json.dumps(filtered, indent=2, ensure_ascii=False) + "\n", encoding="utf-8", newline="\n")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: filter-memories.py <export.json>")
    main(Path(sys.argv[1]))
