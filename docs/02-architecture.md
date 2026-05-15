# Architecture

## High-level flow

```txt
Community Channel
  -> Webhook Adapter
  -> IncomingMessage Normalizer
  -> Conversation Matcher
  -> Report Service
  -> AI Pipeline
  -> Risk Assessment
  -> Peace Intelligence Graph
  -> Alert Routing
  -> Dashboard + Notifications
  -> Two-Way Response / Broadcast
```

## Core modules

### Channel adapters

Adapters normalize inbound messages from Twilio SMS, Twilio Voice, WhatsApp, Telegram, and web forms.

They must output the shared `IncomingMessage` model.

### Conversation service

Responsible for creating and resuming anonymous conversations. It links messages from the same external identity and supports manual or high-confidence AI linking across channels.

### AI pipeline

Responsible for classification, translation, summarization, entity extraction, risk scoring, response drafting, and safe broadcast drafting.

### Graph service

Creates graph-like links between reports, locations, rumors, categories, incidents, responders, and evidence.

For MVP, use PostgreSQL tables and relational queries. Do not add a graph database unless necessary.

### Alert routing

Routes high-risk reports to trusted responders by region, category, language, role, and urgency.

### Two-way response

Allows a mediator or NGO to respond from dashboard. The message goes back through the reporter's last active channel.

### Broadcast center

Allows approved peace actors to create, approve, and send verified safety guidance across voice calls, SMS, WhatsApp, and Telegram.

## Important boundaries

- HTTP handlers do not contain business logic.
- Channel services do not decide conflict risk.
- AI services return structured JSON.
- Broadcast sending requires approval.
- Dashboard never shows raw identifiers.
