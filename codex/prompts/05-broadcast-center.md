# Codex Prompt 05: Broadcast Center

## Goal

Implement approved multi-channel broadcasts through voice calls, SMS, WhatsApp, and Telegram.

## Context

Use:
- `AGENTS.md`
- `docs/05-broadcast-design.md`
- `docs/09-safety-and-ethics.md`
- `docs/04-api-contracts.md`

## Implement

1. Broadcast campaign model and repository.
2. Broadcast recipients and deliveries.
3. `POST /api/broadcasts`.
4. `POST /api/broadcasts/{id}/approve`.
5. `POST /api/broadcasts/{id}/send`.
6. `GET /api/broadcasts/{id}/deliveries`.
7. Broadcast service with approval guard.
8. Broadcast sender interfaces.
9. Mock SMS, WhatsApp, Telegram, and Voice senders.
10. Twilio voice broadcast skeleton using TwiML callback URL pattern.
11. Tests for approval guard, consent filtering, and delivery status.

## Constraints

- Never send draft or unapproved broadcasts.
- Filter recipients by consent.
- Audit create, approve, and send actions.
- Keep messages de-escalatory.

## Done when

- Approved broadcast can queue deliveries to all supported channels.
- Unapproved broadcast cannot send.
- Delivery statuses are persisted.
- Tests pass.
