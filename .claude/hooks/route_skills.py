"""UserPromptSubmit: ask laya which skills matter for this prompt, inject pointers to the top ones."""
import json
import sys

from laya import TMP, config, log, noul, read_event, skills


def main():
    event = read_event()
    prompt = event.get("prompt", "")
    if not prompt.strip():
        return
    cfg = config()
    cfg["stateBudgetChars"] = cfg["routeBudgetChars"]
    lib = skills(cfg)
    if not lib:
        return

    seen_file = TMP / ("jev-injected-%s.json" % event.get("session_id", "default"))
    seen = set(json.loads(seen_file.read_text())) if seen_file.exists() else set()
    todo = [s for s in lib if s["name"] not in seen]

    scores = {}
    for i in range(0, len(todo), 16):
        chunk = todo[i : i + 16]
        qs = {
            "s%d" % (i + j): "Would the skill '%s' (%s) be used to do this request?" % (s["name"], s["description"][:160])
            for j, s in enumerate(chunk)
        }
        for key, p in noul(cfg, prompt, qs).items():
            scores[todo[int(key[1:])]["name"]] = p

    picked = sorted((s for s in todo if scores.get(s["name"], 0) >= cfg["threshold"]),
                    key=lambda s: -scores[s["name"]])[: cfg["maxSkillsPerTurn"]]
    log("route: %s" % {s["name"]: round(scores.get(s["name"], 0), 2) for s in todo})
    if not picked:
        return

    seen.update(s["name"] for s in picked)
    TMP.mkdir(parents=True, exist_ok=True)
    seen_file.write_text(json.dumps(sorted(seen)))
    lines = ["laya picked these skills for this prompt (probability). Read the file or call the Skill tool if relevant:"]
    lines += ["- %s (%.2f): %s [%s]" % (s["name"], scores[s["name"]], s["description"][:200], s["path"]) for s in picked]
    print(json.dumps({"hookSpecificOutput": {"hookEventName": "UserPromptSubmit",
                                             "additionalContext": "\n".join(lines)}}))


if __name__ == "__main__":
    try:
        main()
    except Exception as e:  # fail open: never block a prompt
        log("route_skills error: %r" % e)
        sys.exit(0)
