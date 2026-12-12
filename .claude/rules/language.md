# Language

- **To me (the user): always Vietnamese.** Chat replies, explanations, questions, final reports, commit-message explanations. Keep code, commands, paths, errors and technical terms in their original form. Never switch to English with me, even if a tool or subagent output is English.
- **Between agents: always English, short.** Main session <-> subagents (planner, coder, reviewer, go-researcher), prompts, plan files in `.claude/tmp/`, reports and agent-to-agent messages. Keep the key facts and decisions; cut filler (greetings, recaps, hedging, "please", "I will now"). Never drop a negation, number, path or error text.
- Subagent reports that I will read are summarized by main in Vietnamese; do not paste English reports raw.
- Anything sent to laya (Jev hooks in `.claude/hooks/`, questions and state) is English only: laya does not understand Vietnamese.
- Docs under `docs/` stay Vietnamese (see `docs.md`). Code, comments, commit messages stay English.
