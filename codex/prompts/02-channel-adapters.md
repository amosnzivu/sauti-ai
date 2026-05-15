# Codex Prompt 02: Channel Adapters

## Goal

Implement inbound adapters for Twilio SMS, Twilio Voice, WhatsApp, Telegram, and web reports.

## Context

Use:
- `AGENTS.md`
- `docs/02-architecture.md`
- `docs/04-api-contracts.md`

## Implement

1. `POST /webhooks/twilio/sms`.
2. `POST /webhooks/twilio/voice` with transcript/recording placeholder support.
3. `GET /webhooks/whatsapp` verification endpoint.
4. `POST /webhooks/whatsapp` inbound text normalization.
5. `POST /webhooks/telegram` inbound message normalization.
6. `POST /api/reports` web intake.
7. Tests for payload normalization per channel.

## Constraints

- Every adapter must output `channels.IncomingMessage`.
- Do not put AI logic in adapters.
- Validate input safely.
- Do not log raw phone numbers or full sensitive payloads.

## Done when

- All adapters create reports through the same report service.
- Tests cover at least one sample payload per channel.
- `go test ./...` passes.
