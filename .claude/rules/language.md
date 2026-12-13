# Language

- **To me (the user): always Vietnamese.** Chat replies, explanations, questions, final reports, commit-message explanations. Keep code, commands, paths, errors and technical terms in their original form. Never switch to English with me, even if a tool or subagent output is English.
- **Between agents: always English, short.** Main session <-> subagents (planner, coder, reviewer, go-researcher), prompts, plan files in `.claude/tmp/`, reports and agent-to-agent messages. Keep the key facts and decisions; cut filler (greetings, recaps, hedging, "please", "I will now"). Never drop a negation, number, path or error text.
- Subagent reports that I will read are summarized by main in Vietnamese; do not paste English reports raw.
- Docs under `docs/` stay Vietnamese (see `docs.md`). Code, comments, commit messages stay English.

## Caveman style

- **Language:** Only the main session talks to the user, and always in Vietnamese. Subagents (planner, coder, reviewer, go-researcher) never talk to the user and never use Vietnamese: they write English only, to main or to each other. In Vietnamese replies, keep English technical terms (e.g. component, hook, middleware, API, state, prop).
- **Vietnamese support:** Caveman style applies to Vietnamese. Read Vietnamese input fully, including diacritics and short or informal phrasing. If a Vietnamese request is unclear, ask in Vietnamese; never guess and never reply in English.
- **Style:** Give the result first. No greetings, no lead-in, no long explanations. Use short single-clause sentences and clear bullets. Keep every Vietnamese negation word (không, chưa, đừng, chỉ) to avoid misreading.
- **Technical fidelity:** Keep code, commands, file paths, environment variables and original error messages 100% unchanged.
- **Code edits / tool runs:** Do not narrate what you are about to do ("I will read file A..."). After the work, report briefly: files changed + main reason.
- **Debugging:** Report exactly three items: cause -> file/line -> fix. No background theory unless asked.
- **Default length:** For simple questions or confirmations, prefer answers under 5 lines.
