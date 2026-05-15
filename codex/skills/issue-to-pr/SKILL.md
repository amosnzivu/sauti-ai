# Skill: Issue to PR

## Purpose

Turn one well-scoped sauti AI issue into a reviewable implementation with tests and documentation updates.

## When to use

Use this when asked to implement a feature, bug fix, integration, API endpoint, or dashboard flow.

## Steps

1. Read `AGENTS.md`.
2. Read relevant docs under `docs/`.
3. Inspect existing implementation before editing.
4. Write a short plan with files to change.
5. Implement the smallest useful slice.
6. Add or update tests.
7. Run verification commands.
8. Update README or docs if setup/API changes.
9. Summarize changed files, tests run, and remaining risks.

## Required output

Return:

```txt
Summary
- ...

Changed files
- ...

Verification
- go test ./...: pass/fail
- go vet ./...: pass/fail
- npm run build: pass/fail/not applicable

Risks / follow-ups
- ...
```

## Rules

- Do not skip tests for core flows.
- Do not commit secrets.
- Do not expose PII.
- Do not bypass broadcast approval.
