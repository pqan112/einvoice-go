"""Run by main before the coder: ask laya which skills/rules the coder needs for this plan.

Usage: python .claude/hooks/coder_hints.py <plan-file>
Appends (or replaces) a '## Jev hints for coder' section in the plan file.
Exit 0 = hints written (or none matched). Exit 2 = laya unavailable: main then relies on the
'### Hints for coder' section that the planner writes (fallback). Never raises.
"""
import re
import sys
from pathlib import Path

from laya import config, log, md_docs, noul, skills

START, END = "<!-- jev-hints:start -->", "<!-- jev-hints:end -->"


def plan_state(text, budget):
    """Goal + Files + Steps are what decide which skill or rule matters; the rest is noise for laya."""
    parts = []
    for head in ("### Goal", "### Files", "### Steps"):
        m = re.search(re.escape(head) + r"\s*\n(.*?)(?=\n### |\Z)", text, re.S)
        if m:
            parts.append(m.group(1).strip())
    return "\n".join(parts)[:budget] or text[:budget]


def main(plan_path):
    plan = Path(plan_path)
    text = plan.read_text(encoding="utf-8")
    cfg = config()
    state = plan_state(text, cfg["stateBudgetChars"])
    lib = skills(cfg) + md_docs(".claude/guides") + md_docs(".claude/rules")
    scores = {}
    for i in range(0, len(lib), 16):
        chunk = lib[i : i + 16]
        qs = {"s%d" % j: "Does the coder need the %s '%s' (%s) to implement this plan?"
              % ("skill" if "/skills/" in s["path"] else "rule", s["name"], s["description"][:120])
              for j, s in enumerate(chunk)}
        for key, p in noul(cfg, state, qs).items():
            scores[chunk[int(key[1:])]["path"]] = p
    picked = sorted((s for s in lib if scores.get(s["path"], 0) >= cfg["threshold"]),
                    key=lambda s: -scores[s["path"]])[:5]
    log("coder_hints: %s" % {s["name"]: round(scores.get(s["path"], 0), 2) for s in lib})
    body = "\n".join("- %s (p=%.2f): %s" % (s["path"], scores[s["path"]], s["description"][:100]) for s in picked) \
        or "- none matched"
    section = "%s\n## Jev hints for coder\nRead these before coding (suggestions, the plan wins on conflict):\n%s\n%s\n" % (START, body, END)
    text = re.sub(re.escape(START) + r".*?" + re.escape(END) + r"\n?", "", text, flags=re.S).rstrip() + "\n\n"
    plan.write_text(text + section, encoding="utf-8")
    print("jev hints written: %d" % len(picked))


if __name__ == "__main__":
    if len(sys.argv) != 2 or not Path(sys.argv[1]).is_file():
        print("usage: coder_hints.py <plan-file>")
        sys.exit(2)
    try:
        main(sys.argv[1])
    except Exception as e:  # laya down, timeout, bad reply: fall back to planner hints
        log("coder_hints error: %r" % e)
        print("jev skipped: %r" % e)
        sys.exit(2)
