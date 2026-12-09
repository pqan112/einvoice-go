"""Check a commit message: <type>/<scope>: <subject> (same rules as the NestJS commitlint).

Usage: check-commit-msg.py <commit-msg-file>
Prints every problem to stderr and exits 1 if any. Merge, revert, fixup, squash
and amend messages are not checked. Stdlib only.
"""

import re
import sys
from pathlib import Path

TYPES = ("feat", "fix", "docs", "style", "refactor", "test", "chore", "revert")
HEADER_PATTERN = re.compile(r"^(\w+)/([\w-]+): (.+)$", re.ASCII)
HEADER_MIN = 10
HEADER_MAX = 160
BODY_MAX = 120
IGNORED_PREFIXES = ("Merge ", 'Revert "', "fixup! ", "squash! ", "amend! ")
SCISSORS = "# ------------------------ >8 ------------------------"
EXAMPLE = "chore/setup: setup commitlint for commit-msg"


def clean(text: str) -> list[str]:
    """Split the message into lines, like git does: no comments, nothing after the scissors line."""
    lines = text.replace("\r", "").split("\n")
    if SCISSORS in lines:
        lines = lines[: lines.index(SCISSORS)]
    lines = [line for line in lines if not line.startswith("#")]
    while lines and not lines[-1].strip():
        lines.pop()
    return lines


def validate(lines: list[str]) -> list[str]:
    if not lines:
        return ["Commit message is empty."]
    header = lines[0]
    if header.startswith(IGNORED_PREFIXES):
        return []

    errors: list[str] = []
    match = HEADER_PATTERN.match(header)
    if match is None:
        errors.append(f"Header does not match '<type>/<scope>: <subject>': {header!r}\n  Example: {EXAMPLE}")
    elif match.group(1) not in TYPES:
        errors.append(f"Unknown type {match.group(1)!r}. Valid types: {', '.join(TYPES)}.")

    if not HEADER_MIN <= len(header) <= HEADER_MAX:
        errors.append(f"Header must be {HEADER_MIN}-{HEADER_MAX} characters, got {len(header)}.")

    if len(lines) > 1 and lines[1].strip():
        errors.append("Leave a blank line between the header and the body.")

    for number, line in enumerate(lines[1:], start=2):
        if len(line) > BODY_MAX:
            errors.append(f"Line {number} is {len(line)} characters, max {BODY_MAX}.")
    return errors


def main(path: Path) -> int:
    errors = validate(clean(path.read_text(encoding="utf-8-sig")))
    for error in errors:
        print(f"commit-msg: {error}", file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: check-commit-msg.py <commit-msg-file>")
    sys.exit(main(Path(sys.argv[1])))
