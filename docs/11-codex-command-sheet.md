# Codex Command Sheet

## Start with planning

```bash
codex
```

Then prompt:

```txt
Read AGENTS.md, docs/01-product-brief.md, and docs/10-implementation-plan.md. Create an implementation plan for Phase 1 only. Do not edit files yet.
```

## Run a builder task

```bash
codex "$(cat codex/prompts/01-bootstrap-go-backend.md)"
```

## Run separate worktrees

```bash
git worktree add ../sauti-ai-backend -b feature/backend-foundation
git worktree add ../sauti-ai-broadcast -b feature/broadcast-center
git worktree add ../sauti-ai-dashboard -b feature/dashboard
```

Run Codex separately inside each worktree.

## Review a change

```txt
Use codex/skills/security-review/SKILL.md. Review the current diff for privacy, PII, webhook, and broadcast approval risks. Fix critical and high issues, add tests, then summarize verification.
```

## Demo preparation

```txt
Use codex/skills/demo-builder/SKILL.md. Make the MVP demo-ready using docs/08-demo-script.md. Add seed data, mock provider mode, and README demo commands.
```

## AGENTS.md update loop

When Codex makes the same mistake twice, ask:

```txt
Review the last issue and suggest a small AGENTS.md update to prevent this mistake in future tasks. Keep the update operational and short.
```
