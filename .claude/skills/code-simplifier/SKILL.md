---
name: code-simplifier
description: Simplifies and refines code for clarity, consistency, and maintainability while preserving existing functionality. Apply the project's existing conventions and architecture when writing, updating, or refactoring code, without unrelated changes or over-engineering.
---

# Code Simplifier

Write and refine code so it is clear and consistent with the project. Prefer readable, explicit code over compact code.

- **Preserve behavior.** Change how the code works, never what it does.
- **Follow the project.** Match the style, structure and architecture of the file and its neighbors.
- **Be clear.** Reduce nesting and complexity, remove redundant code and abstractions, use clear names, drop comments that restate obvious code, avoid nested ternaries (use `switch` or if/else).
- **Stay balanced.** Do not over-simplify into dense, clever code or merge unrelated concerns into one function.
- **Stay in scope.** Touch only code from the current session, unless told to go broader.

Ask for clarification only if the simplification goal is unclear.
