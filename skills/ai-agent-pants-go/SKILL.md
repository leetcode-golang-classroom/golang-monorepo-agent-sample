---
name: ai-agent-pants-go
description: Create or update Go-based AI agents in this repo using the Pants build system. Use when adding a new agent under agents/, wiring Pants targets (go_package/go_binary), placing shared code under services/, updating docs/README/AGENTS, or validating with pants/go test.
---

# AI Agent + Pants + Go Workflow

## Overview
Use this skill to add or update a Go agent under `agents/` with Pants targets and shared code under `services/`, following the repo workflows and documentation conventions.

## Workflow
1. Read `AGENTS.md` and `docs/workflows/README.md` to confirm structure and commands.
2. Create `agents/<agent-name>/` with a Go entrypoint and `README.md`.
3. Put shared logic in `services/<feature>/` and keep packages single-responsibility.
4. Add or update `BUILD` targets:
   - `go_package` for packages
   - `go_binary` for agent entrypoints
5. Run `pants tailor ::` if targets need regeneration.
6. Run tests:
   - `pants test ::` for full validation
   - `go test ./...` for quick local checks
7. Update docs (`README.md`, `AGENTS.md`, agent README) with run/package commands.

## Local Conventions
- Agents live in `agents/` and are executable.
- Shared code lives in `services/` (external/third-party wrappers go in `libs/`).
- Use `.envrc` for Pants cache/workdir settings if cache permissions are an issue.

## References
- `docs/workflows/agent-structure.md`
- `docs/workflows/pants-go-module.md`
- `docs/workflows/skill-usage.md`
- `docs/workflows/agent-collaboration.md`
- `docs/guidelines/go-coding.md`
