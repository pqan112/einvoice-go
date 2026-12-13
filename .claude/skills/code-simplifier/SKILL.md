---
name: code-simplifier
description: Simplifies and refines Go code for clarity, consistency, and maintainability while preserving existing functionality. Use before writing or refactoring code, and as a self-check pass on the finished diff, following the project's conventions without unrelated changes or over-engineering. Triggers: any time Go code under services/ or libs/ is created or edited.
---

# Code Simplifier

Write and refine code so one read is enough. Readable and explicit beats short and clever. The user reads every line, so a hard-to-read line is a defect even when it compiles.

- **Preserve behavior.** Change how the code works, never what it does.
- **Follow the project.** Match the style, structure and rules of the neighbors (`.claude/rules/coding.md`).
- **Stay in scope.** Touch only code from the current commit, unless told to go broader.
- **Stay balanced.** Do not squeeze code into dense one-liners, and do not merge unrelated concerns into one function.

## Checklist (Go)

Run it on your own diff before you report done. Fix every hit.

1. **Nesting of functions.** No closure returning a closure, no `f(a)(b)` call. Use a small struct with the dependencies as fields and methods on it (`type recoverHandler struct{ next http.Handler; logger *slog.Logger }` + `ServeHTTP`), `next` as a normal argument: `filters.Recover(logger, next)`. Each step in its own named method (a deferred `recover()` must be called directly by the deferred method). One returned closure only when the framework needs it (`func Name() gin.HandlerFunc` for `engine.Use`).
2. **One step per line.** Name intermediate values instead of nesting calls or composite literals (e.g. one named variable per transport layer, then build the client). A line that needs two reads gets split.
3. **Indentation.** More than 3 levels (if/for/switch/closure) means early return, a guard clause, or a small named function.
4. **Function size.** A function with several jobs (parse, validate, call, format) gets one named function per job. Name says what it does.
5. **Abstractions.** Delete a wrapper, interface, option or type that has one caller and no boundary reason. No "for later". If two shapes work, write the one a reader understands in one pass.
6. **Comments.** Keep the why; delete comments that restate the code. A known shortcut gets `shortcut: <limit>, <when to upgrade>`.
7. **Errors and context.** Do not drop error handling or `ctx` while simplifying. Wrapping stays `%w`.
8. **Dead code.** Remove what your change made unused (helpers, imports, params, old comments that now lie).

Ask for clarification only if the simplification goal is unclear.
