# Codex Prompt 07: Security Hardening

## Goal

Audit and harden webhook, privacy, anonymity, and broadcast flows.

## Context

Use:
- `AGENTS.md`
- `docs/09-safety-and-ethics.md`
- Current implementation.

## Review areas

1. Secrets handling.
2. Webhook validation.
3. Rate limiting.
4. PII exposure.
5. Dashboard data leakage.
6. Broadcast approval bypass.
7. Audit logging.
8. SQL injection.
9. Error responses.
10. Logging safety.

## Implement fixes

Fix critical and high issues directly. Add tests where practical.

## Done when

- Critical issues are fixed.
- Tests cover broadcast approval guard and identity protection.
- `go test ./...` passes.
- Summary lists risks found and fixed.
