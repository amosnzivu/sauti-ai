# Codex Expert Workflow

## Use Codex like a team, not autocomplete

Codex should be used to design intent, encode context, execute implementation, test, review, and document.

## Repo guidance

`AGENTS.md` is the durable repo guide. Codex reads AGENTS.md before work, so keep it practical and task-focused.

## Prompt structure

Every task prompt should include:

1. Goal.
2. Context pointers.
3. Constraints.
4. Done when.

## Parallel agents

Run separate agents/worktrees for:

- backend bootstrap
- channel adapters
- AI pipeline
- broadcast center
- dashboard
- tests
- security review

Never run multiple write agents in the same working tree.

## Recommended roles

### Explorer

Read-only. Maps existing code and dependencies. Does not edit.

### Builder

Writes implementation and tests for one bounded feature.

### Reviewer

Reviews diffs, checks architecture, suggests fixes.

### Security

Audits privacy, webhook validation, PII safety, broadcast approval gates, and secret handling.

### Demo

Builds demo data, scripts, and presentation-ready flows.

## Skills

Use repo-local skills in `codex/skills/` for repeatable workflows:

- `issue-to-pr`
- `security-review`
- `demo-builder`

## Automation ideas

- Nightly dependency drift scan.
- Daily failing-test triage.
- PR security review.
- Weekly AGENTS.md retrospective update.

## CI integration

For PR gating, use CI-triggered Codex review with structured findings. Scheduled automations are better for recurring scans, not merge gates.
