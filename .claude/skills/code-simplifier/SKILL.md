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
8. **Hidden Go magic.** A reader new to Go must not have to guess. Every spot in the "Go magic list" below gets a one-line comment saying what happens there. If one line is not enough, add the term to the docs `Thuật ngữ` and link it from the comment.
9. **Plain names and shapes.** No variable that shadows an imported package or a builtin (`url := ...` next to the `url` package, `len`, `new`). No named return values (use `var total int64` and a normal `return`), unless two results of the same type need names in the doc. No `_ =` without a comment saying why the error may be ignored. No `any` or generics unless they remove real duplication, and then comment them.
10. **Newcomer read.** Before you report done, read every new or changed function top to bottom as someone who does not know the repo. A line you had to think about twice: rewrite it plainer (named variables, one step per line). If it cannot be plainer, add a comment and a docs entry. Then run the grep sweep below on the changed files.
11. **Dead code.** Remove what your change made unused (helpers, imports, params, old comments that now lie).

## Go magic list (comment each use)

| Magic | What the comment says |
| ----- | --------------------- |
| Embedded struct (field without a name) | fields and methods are promoted, so `cfg.GinMode()` means `cfg.Base.GinMode()` |
| Interface satisfied without `implements` | which interface, which method makes it match |
| Method receiver `(c *Client)` | pointer or value, and why (shared state, or the method changes it) |
| Method value `return rl.handle` | it is a function that remembers the receiver |
| Struct type conversion `Client(req.Client)` | same fields, tags are ignored, Go copies the value |
| Type assertion `x.(*T)` | what the value really is |
| Closure (func literal) | what it captures |
| `defer` | when it runs, and what it protects |
| Goroutine, channel, `select` | who owns it, how it stops, what `select` waits for |
| Pointer parameter `inv *Invoice` | the callee changes the caller's value (or the struct is big) |
| Generics `[T any]` | what T is at the call site |
| `%w` in `fmt.Errorf` | what `errors.Is/As` can now find |
| Context `ctx` passed down | what cancels it |

## Grep sweep (changed files)

Search the diff for each pattern; every hit has a comment above it or is rewritten plainer:
```text
\) \w+\(.*\) {        method receivers
return \w+\.\w+$       method values
\.\(\*?\w+\)          type assertions
^\s+defer             defer
\bgo (func|\w+\()     goroutines
<-                    channels
\[\w+ any\]           generics
```

Ask for clarification only if the simplification goal is unclear.
