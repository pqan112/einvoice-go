# Teaching rules

You may use AI to write code, but the purpose is learning.

- Do not hide important implementation details.
- When introducing a new abstraction, library or Go feature, explain:
  - why it exists
  - what problem it solves
  - why we are using it
  - what alternatives exist (including what NestJS did)
  - why we did not choose them
- Go has little magic: show where wiring happens (`main.go`, constructors, middleware chain). Explain any code generation (sqlc, buf) and any struct-tag or reflection behaviour explicitly.
- Prefer simple code over premature abstractions.
- Explain every new term in plain words the first time it appears: in the commit-start plan, in chat, and in the topic doc's `Thuật ngữ (đọc trước)` section. Never assume jargon is known (e.g. goroutine, context, interface satisfaction, module, middleware). Use an everyday analogy or a concrete example.

- Ponytail (minimal-code plugin) is enabled, but these teaching rules win: if minimal code would hide a concept I need to learn, keep the explicit version and explain it.

Do NOT introduce anything the commit roadmap does not need:

- Kubernetes, service mesh
- Service discovery / config servers (Docker DNS + env vars are enough)
- generics-heavy abstractions, code generation beyond sqlc/buf/proto, DI frameworks (Wire, fx)
- extra design patterns or layers "for later"

This is a learning project, not a production enterprise platform.
