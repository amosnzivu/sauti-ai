# API Contracts

## Health

`GET /health`

Response:

```json
{
  "status": "ok"
}
```

## Create web report

`POST /api/reports`

Request:

```json
{
  "text": "There is tension near the water point",
  "channel": "web",
  "location_hint": "near the market",
  "language_hint": "en"
}
```

Response:

```json
{
  "report_id": "rep_123",
  "conversation_id": "conv_123",
  "public_case_id": "AM-2026-0001",
  "risk_score": 76,
  "risk_level": "high"
}
```

## Respond to alert

`POST /api/alerts/{id}/respond`

Request:

```json
{
  "responder_id": "res_123",
  "message": "Thank you. Please stay safe. Can you confirm the nearest landmark?"
}
```

Response:

```json
{
  "response_message_id": "msg_123",
  "delivery_status": "queued"
}
```

## Create broadcast

`POST /api/broadcasts`

Request:

```json
{
  "title": "Water point rumor correction",
  "purpose": "Prevent retaliation caused by an unverified rumor",
  "target_region": "Demo Region",
  "target_channels": ["sms", "whatsapp", "telegram", "voice"],
  "body": "Verified local mediators are checking the water point report. Please avoid sharing unverified claims and contact community leaders for updates.",
  "voice_script": "This is a peace update. Mediators are checking the water point report. Please avoid spreading unverified claims.",
  "language": "en",
  "priority": "high"
}
```

Response:

```json
{
  "broadcast_id": "bc_123",
  "status": "draft"
}
```

## Approve broadcast

`POST /api/broadcasts/{id}/approve`

Request:

```json
{
  "approver_id": "res_123"
}
```

Response:

```json
{
  "broadcast_id": "bc_123",
  "status": "approved"
}
```

## Send broadcast

`POST /api/broadcasts/{id}/send`

Response:

```json
{
  "broadcast_id": "bc_123",
  "status": "sending",
  "queued_recipients": 142
}
```
