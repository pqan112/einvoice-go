# Teaching rules

- Do not hide implementation details.
- For a new abstraction, library or Go feature explain: why it exists and what problem it solves; why we use it; the alternatives (including what NestJS did) and why we did not choose them.
- Go has little magic: show where wiring happens (`main.go`, constructors, the `samber/do/v2` container from commit 20c, middleware chain). Explain code generation (sqlc, buf) and struct-tag or reflection behaviour explicitly.
- Prefer simple code over premature abstractions.
- Explain every new term in plain words, with an everyday analogy or example, the first time it appears: in the commit-start plan, in chat and in the topic doc glossary (`.claude/rules/docs.md`). Never assume jargon is known (goroutine, context, interface satisfaction, module, middleware).
- The Ponytail plugin is enabled, but these rules win: if minimal code would hide a concept I need to learn, keep the explicit version and explain it.

Do NOT introduce anything the roadmap does not need: Kubernetes or service mesh; service discovery or config servers (Docker DNS + env vars suffice); generics-heavy abstractions, code generation beyond sqlc/buf/proto, DI frameworks other than `samber/do/v2` (Wire, fx); design patterns or layers "for later". This is a learning project, not a production platform.
