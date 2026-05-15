# Implementation Plan

## Phase 1: Backend foundation

Build Go API, config, database connection, migrations, health check, report service, conversation service, and mock AI classifier.

## Phase 2: Omnichannel intake

Implement Twilio SMS, Twilio Voice, WhatsApp, Telegram, and web report intake. Normalize every payload into `IncomingMessage`.

## Phase 3: AI intelligence

Add structured AI classification, translation, summarization, risk scoring, explanation, and safe follow-up question.

## Phase 4: Two-way response

Add mediator response endpoint, response persistence, channel sender interfaces, and provider senders.

## Phase 5: Broadcast center

Add broadcast campaigns, approval flow, recipients, deliveries, and channel-specific broadcast senders for voice, SMS, WhatsApp, and Telegram.

## Phase 6: Dashboard

Build overview, alerts, case detail, timeline, map, response box, broadcast console, and delivery tracking.

## Phase 7: Security and demo polish

Add webhook validation, rate limiting, audit logs, privacy checks, seed data, demo scripts, and final README.

## Best parallelization

Run these as separate Codex agents/worktrees:

1. Backend foundation.
2. Channel adapters.
3. AI pipeline.
4. Broadcast center.
5. Dashboard.
6. Security/tests.

Merge through PR-style review to avoid conflicts.
