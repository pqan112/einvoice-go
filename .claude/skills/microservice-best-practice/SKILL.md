---
name: microservice-best-practice
description: Answers microservice design questions (service-to-service calls, resilience, consistency, saga, messaging, observability) from authoritative sources, with citations. Use when planning or deciding anything about how services talk, fail or stay consistent. Never answer such a question from memory.
---

# Microservice best practice

Every architecture decision needs a source. Look it up, cite it, then apply it to this repo.

## Sources (whitelist)

| Topic                                  | Site                                              |
| -------------------------------------- | ------------------------------------------------- |
| Patterns (saga, API gateway, outbox)   | microservices.io                                  |
| Newman / Fowler (service boundaries)   | martinfowler.com                                  |
| Cloud design patterns, resilience      | learn.microsoft.com/azure/architecture            |
| Reliability, operations                | docs.aws.amazon.com/wellarchitected               |
| SLO, retries, cascading failure        | sre.google/books                                  |

Other sites only when all of these are silent; say so.

## Steps

1. Write the question as one sentence (e.g. "batch lookup or N calls between invoice and product?").
2. Run agent `go-researcher` with: the question, the whitelist above, and "architecture question: use these sources, not only go.dev". Several independent questions run in parallel.
3. Read the answer. No source found: say "no source", never fill the gap from memory.
4. Reply in this format, one block per question:
   - **Pattern:** name
   - **Rule:** at most 3 lines
   - **Source:** URL
   - **Here:** how it applies to this repo (file or commit)
   - **Trade-off:** what we give up

## Rules

- Cite only what the page says. Quote or paraphrase closely; do not add claims.
- Say when advice assumes scale or infrastructure this learning project does not have.
- Nothing here is used to add a pattern the roadmap does not need.
