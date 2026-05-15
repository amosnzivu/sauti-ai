# AGENTS.md

## Project

sauti AI.

A multilingual, anonymous, two-way omnichannel peace intelligence platform for conflict-prone communities.

People report early conflict signals through SMS, voice calls, WhatsApp, Telegram, or web. AI agents classify, translate, summarize, connect, and analyze reports into a real-time peace intelligence graph. Trusted mediators, NGOs, women peace groups, youth leaders, community leaders, and legal aid actors can respond back through the same channel or broadcast verified safety guidance across voice calls, SMS, WhatsApp, and Telegram.

This is community-led peace infrastructure. It is not a surveillance, policing, military intelligence, or political monitoring product.

## MVP

Build a working MVP that demonstrates:

1. Omnichannel intake.
2. Anonymous conversation continuity.
3. AI classification, translation, summarization, risk scoring, and response drafting.
4. Peace intelligence graph.
5. Two-way responses through the same channel.
6. Multi-channel broadcast through voice calls, SMS, WhatsApp, and Telegram.
7. Realtime dashboard for NGOs and mediators.
8. Low-connectivity support through SMS and voice.
9. Strong privacy, safety, and auditability.
10. Expert Codex usage through parallel agents, skills, review workflows, tests, and structured prompts.

## Product principles

- Community safety comes first.
- Anonymous by default.
- Protect reporter identity.
- AI supports trusted human peace actors, it does not replace them.
- Prefer de-escalation over accusation.
- Every risk score must include an explanation.
- Every alert must explain why it was triggered.
- Every generated message must be calm, neutral, and non-inflammatory.
- Voice and SMS are first-class channels.
- Broadcasts must be verified, approved, and logged.
- Avoid political bias.
- Never encourage confrontation, vigilantism, retaliation, or tactical violence.

## Tech stack

Backend:
- Go.
- Chi router preferred.
- PostgreSQL.
- Redis for queues, rate limiting, and broadcast jobs.
- SQL migrations.
- Docker Compose for local development.

Frontend:
- React.
- Vite.
- Tailwind CSS.
- Recharts.
- Leaflet or OpenStreetMap.

Channels:
- Twilio SMS.
- Twilio Voice.
- Meta WhatsApp Cloud API.
- Telegram Bot API.
- Web portal.

AI:
- OpenAI API for classification, translation, summarization, risk scoring, entity extraction, report linking, and safe response drafting.

## Repository structure

Use this structure unless an existing repo pattern clearly overrides it:

```txt
cmd/api/main.go
internal/config
internal/http
internal/channels
internal/conversations
internal/reports
internal/ai
internal/graph
internal/routing
internal/responders
internal/broadcast
internal/notifications
internal/db/migrations
web/dashboard
docs
codex/prompts
codex/skills
```

## Architecture rules

Do not put business logic inside HTTP handlers.

Handlers should:
1. Validate input.
2. Normalize request payloads.
3. Call services.
4. Return consistent responses.

Business logic belongs in internal packages.

Channel-specific code belongs in `internal/channels`.

Business services must not depend directly on Twilio, WhatsApp, or Telegram SDKs. Use provider interfaces.

Keep AI outputs structured. Do not rely on free-form AI text for core logic.

## Shared channel model

All inbound adapters normalize into:

```go
package channels

import "time"

type IncomingMessage struct {
    Channel           string
    ExternalUserID    string
    ExternalMessageID string
    Text              string
    MediaURL          string
    LanguageHint      string
    LocationHint      string
    Timestamp         time.Time
    RawPayload         []byte
}
```

All outbound adapters implement:

```go
package channels

import "context"

type ChannelSender interface {
    SendMessage(ctx context.Context, recipient string, message string) error
}
```

Broadcast-capable adapters implement:

```go
package channels

import "context"

type BroadcastSender interface {
    SendBroadcast(ctx context.Context, recipients []Recipient, message BroadcastMessage) (*BroadcastResult, error)
}

type Recipient struct {
    Channel string
    Address string
    Language string
    Consent bool
}

type BroadcastMessage struct {
    Title string
    Body string
    VoiceScript string
    Language string
    Priority string
    ApprovedBy string
}

type BroadcastResult struct {
    Sent int
    Failed int
    ProviderMessageIDs []string
}
```

Use channel names consistently:

```txt
sms
voice
whatsapp
telegram
web
```

## Core domain names

Use these names consistently:

- Conversation
- ChannelIdentity
- Report
- Incident
- PeaceSignal
- RiskAssessment
- Alert
- Responder
- ResponseMessage
- BroadcastCampaign
- BroadcastRecipient
- BroadcastDelivery
- EvidenceFile
- AuditLog

## Database tables

Core tables:

```txt
conversations
channel_identities
reports
incidents
risk_assessments
alerts
responders
response_messages
broadcast_campaigns
broadcast_recipients
broadcast_deliveries
evidence_files
audit_logs
```

## Required API endpoints

```txt
GET    /health

POST   /webhooks/twilio/sms
POST   /webhooks/twilio/voice
POST   /webhooks/whatsapp
GET    /webhooks/whatsapp
POST   /webhooks/telegram

POST   /api/reports
GET    /api/reports
GET    /api/reports/{id}

GET    /api/conversations
GET    /api/conversations/{id}

GET    /api/alerts
GET    /api/alerts/{id}
POST   /api/alerts/{id}/respond

POST   /api/broadcasts
GET    /api/broadcasts
GET    /api/broadcasts/{id}
POST   /api/broadcasts/{id}/approve
POST   /api/broadcasts/{id}/send
GET    /api/broadcasts/{id}/deliveries

GET    /api/dashboard/summary
GET    /api/dashboard/map
GET    /api/dashboard/timeline/{conversation_id}
```

## AI output contract

Classification must return JSON matching:

```json
{
  "language": "en",
  "translated_text": "...",
  "summary": "...",
  "categories": ["rumor", "resource_dispute"],
  "risk_score": 76,
  "urgency": "high",
  "location_mentions": ["water point"],
  "actors_mentioned": ["one group"],
  "recommended_action": "...",
  "safe_follow_up_question": "...",
  "explanation": "..."
}
```

Risk score:

```txt
0-30 low
31-60 medium
61-80 high
81-100 critical
```

## Broadcast rules

Broadcasts are outbound civic safety messages sent by approved peace actors.

Supported broadcast channels:
- voice calls
- SMS
- WhatsApp
- Telegram

A broadcast must have:
- purpose
- target audience
- target region
- message body
- optional voice script
- priority
- approval status
- creator
- approver
- delivery logs

Broadcasts must be:
- verified before sending
- de-escalatory
- non-partisan
- non-inflammatory
- short and clear
- translated where needed
- respectful of consent and opt-out rules

Never allow unapproved broadcasts to be sent.

## Privacy rules

- Hash external user identifiers where possible.
- Encrypt reply addresses when plaintext is required for outbound messaging.
- Do not display raw phone numbers or chat IDs in the dashboard.
- Never expose reporter identity without explicit consent.
- Do not log secrets or full sensitive reports.
- Evidence must have source channel, timestamp, case ID, and integrity hash.

## Security rules

- Validate all public webhooks.
- Use provider signature validation where available.
- Rate limit public endpoints.
- Use parameterized database queries.
- Never commit secrets.
- Return safe error messages.
- Do not expose stack traces in production.
- Audit all sensitive actions: alert response, broadcast approval, broadcast sending, evidence access, and identity reveal.

## Commands

Backend:

```bash
go mod tidy
go test ./...
go vet ./...
go run ./cmd/api
```

Docker:

```bash
docker compose up --build
```

Frontend:

```bash
cd web/dashboard
npm install
npm run dev
npm run build
npm run lint
```

## Testing requirements

Add tests for meaningful behavior. Minimum tests:

- SMS payload normalization.
- Voice transcript normalization.
- WhatsApp payload normalization.
- Telegram payload normalization.
- Report creation.
- Conversation matching.
- AI JSON parsing.
- Risk score mapping.
- Alert creation.
- Two-way response routing.
- Broadcast creation.
- Broadcast approval guard.
- Broadcast recipient filtering by consent.
- Broadcast delivery status tracking.
- Webhook validation.

## Done when

A task is complete only when:

1. Code compiles.
2. Tests pass.
3. New behavior is covered by tests where practical.
4. No secrets are committed.
5. Public endpoints validate input.
6. Reporter identity remains protected.
7. Broadcasts cannot send without approval.
8. The demo flow still works.
9. README or docs are updated if setup changed.
10. The implementation follows this AGENTS.md.

## Codex workflow

For every task:

1. Read this file and relevant docs first.
2. Inspect existing files before editing.
3. Match existing patterns.
4. Make a short plan.
5. Implement the smallest useful slice.
6. Add or update tests.
7. Run verification commands.
8. Summarize changed files and checks.

Use separate worktrees or branches for parallel agents.

## Recommended parallel agents

- Explorer Agent: read-only dependency and architecture mapping.
- Channel Adapter Agent: SMS, Voice, WhatsApp, Telegram, Web.
- AI Pipeline Agent: classification, risk scoring, response drafting.
- Broadcast Agent: voice/SMS/WhatsApp/Telegram broadcast center.
- Dashboard Agent: React UI, map, timeline, broadcast console.
- Security Agent: webhooks, anonymity, PII, approval guards, audit logs.
- Test Agent: unit, integration, demo scenario tests.

## Avoid

Do not build:

- generic chatbot
- generic customer support platform
- police surveillance tool
- military intelligence tool
- political monitoring system
- one-way complaint box
- dashboard-only mockup with no working channel flow

Build a working peace coordination MVP.
