"""PostToolUse (Edit|Write): fast gate. Ask laya atomic questions about the change; block on a clear violation."""
import json
import subprocess
import sys

from laya import ROOT, TMP, config, log, noul, read_event

CODE_EXT = {".go", ".sql", ".proto", ".py", ".json", ".toml", ".yml", ".yaml", ".sh", ".mod"}
SKIP_NAMES = {".env.example", "openapi.yaml"}

BLOCKING = {
    "secret": "Does this change hardcode a real secret, password, token or private key?",
}
# laya (num_ctx 512) is too noisy to block on anything but secrets; sysconfig is a path rule instead.
SYSCONFIG = (".claude/settings", ".githooks/", ".github/", ".golangci.yml", "go.mod", ".air.toml")
ADVISORY = {
    "errors": "Does this Go code ignore an error or skip basic error handling?",
}
RISK = "Is this a large or risky architectural change (new service boundary, data model, auth, messaging)?"


def change_text(path):
    rel = path.relative_to(ROOT).as_posix()
    diff = subprocess.run(["git", "diff", "-U0", "--", rel], cwd=ROOT, capture_output=True, text=True).stdout
    if not diff:  # new untracked file: use its content
        diff = path.read_text(encoding="utf-8", errors="replace")
    added = [l[1:] for l in diff.splitlines() if l.startswith("+") and not l.startswith("+++")] or diff.splitlines()
    return "file: %s\n%s" % (rel, "\n".join(added))


def main():
    event = read_event()
    file_path = (event.get("tool_input") or {}).get("file_path")
    if not file_path:
        return
    path = (ROOT / file_path) if not file_path.startswith(("/", "\\")) and ":" not in file_path[:3] else __import__("pathlib").Path(file_path)
    path = path.resolve()
    if not path.is_file() or ROOT not in path.parents:
        return
    if path.suffix not in CODE_EXT or path.name in SKIP_NAMES or "memory" in path.parts:
        return
    cfg = config()
    state = change_text(path)
    scores = noul(cfg, state, {**BLOCKING, **ADVISORY, "risk": RISK})
    log("guard %s: %s" % (path.name, {k: round(v, 2) for k, v in scores.items()}))
    limit = cfg["guardThreshold"]

    hits = [k for k in BLOCKING if scores.get(k, 0) >= cfg["blockThreshold"]]
    notes = [k for k in ADVISORY if scores.get(k, 0) >= limit]
    if path.relative_to(ROOT).as_posix().startswith(SYSCONFIG):
        notes.append("sysconfig (tool/system config file edited, check it was intended)")
    if scores.get("risk", 0) >= limit:
        TMP.mkdir(parents=True, exist_ok=True)
        with open(TMP / "jev-risk.jsonl", "a", encoding="utf-8") as f:
            f.write(json.dumps({"file": path.relative_to(ROOT).as_posix(), "risk": round(scores["risk"], 2)}) + "\n")
        notes.append("risk")
    if hits:
        why = "; ".join("%s: %s (p=%.2f)" % (k, BLOCKING[k], scores[k]) for k in hits)
        print(json.dumps({"decision": "block",
                          "reason": "Jev guard flagged %s. Fix it now, no reviewer needed. %s" % (path.name, why)}))
    elif notes:
        msg = "Jev guard note on %s: %s. Consider the reviewer agent for deep logic review (see .claude/tmp/jev-risk.jsonl)." % (path.name, ", ".join(notes))
        print(json.dumps({"hookSpecificOutput": {"hookEventName": "PostToolUse", "additionalContext": msg}}))


if __name__ == "__main__":
    try:
        main()
    except Exception as e:  # fail open
        log("guard_diff error: %r" % e)
        sys.exit(0)
