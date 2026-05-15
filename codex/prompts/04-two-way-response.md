# Codex Prompt 04: Two-Way Response

## Goal

Implement mediator response flow so trusted responders can reply to reporters through the reporter's last active channel.

## Context

Use:
- `AGENTS.md`
- `docs/04-api-contracts.md`
- `docs/09-safety-and-ethics.md`

## Implement

1. `POST /api/alerts/{id}/respond`.
2. Responder validation.
3. Response message persistence.
4. Channel sender interface.
5. Mock senders for tests.
6. Twilio SMS sender skeleton.
7. WhatsApp sender skeleton.
8. Telegram sender skeleton.
9. Voice response note if direct voice reply is not supported yet.
10. Timeline update.
11. Tests for routing response through last active channel.

## Constraints

- Do not expose responder private contacts.
- Do not expose reporter identity.
- Message must be short and de-escalatory.

## Done when

- A dashboard/API responder can send a reply.
- Delivery status is tracked.
- Tests pass.
