---
name: code-review-commit-range
description: Review changes in a specified Git commit range for this repo using docs/guidelines/go-coding.md as the standard. Use when asked to perform code reviews scoped to commits, and categorize findings by MUST/SHOULD/SUGGEST severity.
---

# Commit Range Code Review

## Overview
Use this skill to review a specific commit range and report findings with severity levels based on the repo's Go coding guidelines.

## Workflow
1. Identify the commit range provided by the user (e.g., `HEAD~3..HEAD`).
2. Collect the diff for that range (prefer `git diff <range>` or `git show <range>` as needed).
3. Review only the changes in that range, not the full repo.
4. Evaluate against `docs/guidelines/go-coding.md` and repo conventions.
5. Report findings in severity order:
   - `MUST`: build-breaking issues or correctness failures.
   - `SHOULD`: behavior-impacting issues that do not break build.
   - `SUGGEST`: non-functional improvements (style, readability, minor refactors).
6. Include file references and concise explanations; ask clarifying questions if needed.

## Output Format
- Start with a summary of the reviewed commit range.
- List findings grouped by severity: `MUST`, `SHOULD`, `SUGGEST`.
- If no findings, state explicitly.

## References
- `docs/guidelines/go-coding.md`
- `AGENTS.md`
