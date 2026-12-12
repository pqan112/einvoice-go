"""Shared helpers for the laya (Ollama /v1/systemone) hooks. Every hook fails open."""
import json
import re
import sys
import time
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
HOME = ROOT / ".claude" / "jev-skills"
TMP = ROOT / ".claude" / "tmp"
DEFAULTS = {
    "baseUrl": "http://localhost:11434",
    "apiKey": "ollama",
    "model": "laya",
    "threshold": 0.6,
    "maxSkillsPerTurn": 3,
    # laya ships with num_ctx 512: a longer state makes Ollama answer 400.
    "stateBudgetChars": 900,
    "routeBudgetChars": 300,  # Vietnamese needs ~2x tokens per char; 500+ chars overflow num_ctx 512
    "timeoutSec": 12,
    "libraries": [".claude/jev-skills/library", ".claude/skills"],
    "guardThreshold": 0.9,
    "blockThreshold": 0.95,
}


def config():
    cfg = dict(DEFAULTS)
    path = HOME / "config.json"
    if path.exists():
        cfg.update(json.loads(path.read_text(encoding="utf-8")))
    return cfg


def log(msg):
    try:
        TMP.mkdir(parents=True, exist_ok=True)
        with open(TMP / "jev-hook.log", "a", encoding="utf-8") as f:
            f.write(time.strftime("%H:%M:%S ") + msg + "\n")
    except OSError:
        pass


def noul(cfg, state, questions):
    """questions: {name: instruction}. Returns {name: probability 0..1}."""
    body = {
        "model": cfg["model"],
        "state": state[: cfg["stateBudgetChars"]],
        "questions": {k: {"type": "noul", "instructions": v} for k, v in questions.items()},
    }
    req = urllib.request.Request(
        cfg["baseUrl"].rstrip("/") + "/v1/systemone",
        data=json.dumps(body).encode("utf-8"),
        headers={"content-type": "application/json", "authorization": "Bearer " + cfg["apiKey"]},
    )
    with urllib.request.urlopen(req, timeout=cfg["timeoutSec"]) as r:
        answers = json.load(r)["answers"]
    return {k: v["noul"] for k, v in answers.items()}


def read_event():
    try:
        return json.load(sys.stdin)
    except ValueError:
        return {}


def md_docs(rel_dir):
    """Plain markdown docs (rules, guides): name = file stem, description = first heading."""
    found = []
    for md in sorted((ROOT / rel_dir).glob("*.md")):
        text = md.read_text(encoding="utf-8", errors="replace")
        title = re.search(r"^#\s+(.+)$", text, re.M)
        found.append({"name": md.stem, "description": title.group(1) if title else md.stem,
                      "path": md.relative_to(ROOT).as_posix()})
    return found


def skills(cfg):
    found = []
    for lib in cfg["libraries"]:
        for md in sorted((ROOT / lib).rglob("SKILL.md")):
            text = md.read_text(encoding="utf-8", errors="replace")
            m = re.match(r"---\s*\n(.*?)\n---", text, re.S)
            meta = m.group(1) if m else ""
            name = re.search(r"^name:\s*(.+)$", meta, re.M)
            desc = re.search(r"^description:\s*(.+)$", meta, re.M)
            found.append({
                "name": (name.group(1) if name else md.parent.name).strip().strip("\"'"),
                "description": (desc.group(1) if desc else "").strip().strip("\"'"),
                "path": md.relative_to(ROOT).as_posix(),
            })
    return found
