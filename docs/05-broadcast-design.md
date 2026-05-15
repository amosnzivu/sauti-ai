# Broadcast Design

## Goal

Allow trusted peace actors to send verified, approved, de-escalation messages across:

- Twilio voice calls
- Twilio SMS
- Meta WhatsApp
- Telegram

Broadcasts are for safety guidance, rumor correction, mediation updates, resource information, and urgent de-escalation support.

## Broadcast flow

```txt
Responder creates broadcast
  -> AI safety review and translation draft
  -> Human approval
  -> Recipient selection by region/channel/consent
  -> Queue delivery jobs
  -> Send through channel adapters
  -> Track delivery status
  -> Show delivery dashboard
  -> Store audit logs
```

## Required safety gates

A broadcast cannot send unless:

1. Status is `approved`.
2. Approver is a trusted responder.
3. Message has no inflammatory content.
4. Target recipients have consent where required.
5. Target region and purpose are defined.
6. Audit log is created.

## Voice broadcast

Use Twilio Voice to call recipients and play a short message using TwiML.

Voice broadcast message must be shorter than SMS body when possible.

Example script:

```txt
This is a peace update. Local mediators are checking the water point report. Please avoid sharing unverified claims. For help, reply by SMS or contact your community peace committee.
```

## SMS broadcast

Use Twilio SMS for low-connectivity recipients.

SMS should be short, clear, and actionable.

## WhatsApp broadcast

Use Meta WhatsApp Cloud API. For production, use approved templates where required. For MVP demo, support simple outbound messages to test recipients.

## Telegram broadcast

Use Telegram Bot API to send messages to subscribed chat IDs or groups.

## Recipient filtering

Recipients should be selected by:

- region
- channel
- language
- consent
- risk relevance
- responder organization scope

## Broadcast delivery statuses

- queued
- sent
- delivered
- failed
- skipped_no_consent
- skipped_missing_address

## Dashboard requirements

Broadcast dashboard should show:

- title
- purpose
- target channels
- status
- approval state
- sent count
- failed count
- per-channel delivery status
- audit history
