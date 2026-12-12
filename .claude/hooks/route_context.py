"""UserPromptSubmit: Jev (laya) picks which guides and skills matter for this task and injects pointers.

Guides live in .claude/guides/ (not auto-loaded). If laya is down or errors, inject the plain index of
guides instead, so Claude can still choose by itself. Fails open: never blocks a prompt.
"""
import json
import sys

from laya import TMP, config, log, md_docs, noul, read_event, skills


def emit(text):
    print(json.dumps({"hookSpecificOutput": {"hookEventName": "UserPromptSubmit", "additionalContext": text}}))


def main():
    event = read_event()
    prompt = event.get("prompt", "")
    if not prompt.strip():
        return
    cfg = config()
    cfg["stateBudgetChars"] = cfg["routeBudgetChars"]
    guides = md_docs(".claude/guides")
    lib = guides + skills(cfg)
    index = "Guides in .claude/guides/ (read the ones the task needs): " + ", ".join(g["name"] for g in guides)

    seen_file = TMP / ("jev-injected-%s.json" % event.get("session_id", "default"))
    seen = set(json.loads(seen_file.read_text())) if seen_file.exists() else set()
    todo = [s for s in lib if s["path"] not in seen]
    scores = {}
    try:
        for i in range(0, len(todo), 16):
            chunk = todo[i : i + 16]
            qs = {"s%d" % j: "Would '%s' (%s) be needed to do this task?" % (s["name"], s["description"][:120])
                  for j, s in enumerate(chunk)}
            for key, p in noul(cfg, prompt, qs).items():
                scores[chunk[int(key[1:])]["path"]] = p
    except Exception as e:  # laya down: fall back to the plain index
        log("route_context fallback: %r" % e)
        emit("Jev skipped. " + index)
        return

    low = prompt.lower()  # laya is English-only and noisy: exact keywords from config.json also count
    for s in todo:
        if any(k in low for k in cfg.get("keywords", {}).get(s["name"], [])):
            scores[s["path"]] = 1.0
    limit = cfg.get("routeThreshold", cfg["threshold"])
    picked = sorted((s for s in todo if scores.get(s["path"], 0) >= limit),
                    key=lambda s: -scores[s["path"]])[: cfg["maxSkillsPerTurn"] + 2]
    log("route: %s" % {s["name"]: round(scores.get(s["path"], 0), 2) for s in todo})
    if not picked:
        return
    seen.update(s["path"] for s in picked)
    TMP.mkdir(parents=True, exist_ok=True)
    seen_file.write_text(json.dumps(sorted(seen)))
    lines = ["Jev picked these for this task (probability). Read the file or call the Skill tool if relevant:"]
    lines += ["- %s (%.2f): %s [%s]" % (s["name"], scores[s["path"]], s["description"][:120], s["path"]) for s in picked]
    lines.append(index)
    emit("\n".join(lines))


if __name__ == "__main__":
    try:
        main()
    except Exception as e:  # fail open
        log("route_context error: %r" % e)
        sys.exit(0)
