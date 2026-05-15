# Skill: Security Review

## Purpose

Review sauti AI changes for privacy, safety, and security risks.

## Focus areas

- Webhook validation.
- PII leakage.
- Raw phone numbers or chat IDs in logs/UI.
- Secrets committed to repo.
- SQL injection.
- Broadcast approval bypass.
- Missing audit logs.
- Unsafe AI-generated messages.
- Missing rate limits.
- Excessive error details.

## Steps

1. Read `AGENTS.md` and `docs/09-safety-and-ethics.md`.
2. Inspect changed files.
3. Identify critical/high/medium/low issues.
4. Write tests for critical issues before fixing where practical.
5. Fix critical and high issues.
6. Run verification.
7. Summarize findings.

## Output format

```txt
Security review

Critical
- ...

High
- ...

Medium
- ...

Low
- ...

Fixes applied
- ...

Verification
- ...
```
