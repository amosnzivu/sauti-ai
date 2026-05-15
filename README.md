# sauti AI

A multilingual, anonymous, two-way omnichannel peace intelligence MVP for conflict-prone communities.

People report early conflict signals through voice, SMS, WhatsApp, Telegram, or web. AI agents classify, translate, summarize, and connect reports into a real-time peace intelligence graph. Trusted mediators and NGOs can respond back through the same channels or broadcast verified safety guidance across voice calls, SMS, WhatsApp, and Telegram before violence spreads.

##codex usage


- `AGENTS.md` gives Codex durable repo guidance.
- `codex/prompts/` contains high-quality task prompts with goal, context, constraints, and done-when checks.
- `codex/skills/` packages repeatable workflows for feature delivery, security review, and demo prep.
- `.codex/config.toml` gives recommended profiles for explorer, builder, reviewer, and security agents.
- `.github/workflows/` includes a PR security-review workflow template.
- `docs/` contains architecture, API contracts, safety rules, broadcast design, and demo script.

## MVP scope

1. Omnichannel intake: Twilio SMS, Twilio Voice, Meta WhatsApp, Telegram, and web.
2. Anonymous conversation continuity across channels.
3. AI classification, translation, summarization, risk scoring, and response drafting.
4. Peace intelligence graph linking reports, locations, rumors, incidents, and responders.
5. Two-way mediator replies through the reporter's original channel.
6. Broadcast center for voice calls, SMS, WhatsApp, and Telegram.
7. Realtime dashboard for alerts, map, timeline, and response actions.
8. Low-connectivity support through SMS and voice-first reporting.

## Suggested build order

Use the prompts in `codex/prompts/` in this order:

1. `01-bootstrap-go-backend.md`
2. `02-channel-adapters.md`
3. `03-ai-pipeline.md`
4. `04-two-way-response.md`
5. `05-broadcast-center.md`
6. `06-dashboard.md`
7. `07-security-hardening.md`
8. `08-demo-script.md`

## Local setup target

Codex should generate the implementation from these docs. The intended final commands are:

```bash
docker compose up --build
go test ./...
go vet ./...
go run ./cmd/api
```

Dashboard target:

```bash
cd web/dashboard
npm install
npm run dev
npm run build
```

Real phone webhook testing through ngrok is documented in `docs/ngrok-webhooks.md`.

## Demo pitch

sauti AI turns fragmented community signals into real-time peace action. It gives communities a safe, anonymous way to report early warning signs, helps trusted peace actors respond faster, and enables verified broadcasts through the same channels people already use.
