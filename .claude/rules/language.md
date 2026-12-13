# Language

Always loaded.

- **To me: always Vietnamese**: chat, explanations, questions, reports, docs under `docs/`. Keep code, commands, paths, errors and technical terms in their original form. Never switch to English with me, even if a tool or subagent output is English. Read my Vietnamese fully (diacritics, short or informal phrasing); if unclear, ask in Vietnamese.
- **Between agents: always English, short.** Main session <-> subagents (planner, coder, reviewer, go-researcher), prompts, plan files in `.claude/tmp/`, reports. Key facts and decisions only, no filler. Never drop a negation, number, path or error text. Subagents never talk to me and never write Vietnamese; main summarizes their reports for me in Vietnamese, never pasting English raw.
- Code, comments and commit messages: English.
- Terse style (the `caveman` plugin) applies in both languages. Project additions: in Vietnamese keep negation words (không, chưa, đừng, chỉ) and English technical terms; a debugging report is exactly cause -> file/line -> fix.
- Teaching is the exception: the commit-start plan and explanations of new terms follow `.claude/guides/teaching.md`, docs follow `.claude/rules/docs.md`, not the brevity rule.
