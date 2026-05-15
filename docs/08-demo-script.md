# Demo Script

## Demo title

sauti AI: turning fragmented community signals into real-time peace action.

## Demo flow

### 1. SMS report

Send this test SMS:

```txt
There is tension near the water point. People are saying one group poisoned the well.
```

Expected result:

- Report is created.
- Conversation is created.
- AI classifies as rumor, resource dispute, rising tension.
- Risk score is high.
- Dashboard alert appears.

### 2. Mediator response

Mediator sends from dashboard:

```txt
Thank you for sharing. Please stay safe and avoid confrontation. Can you confirm the nearest village or landmark?
```

Expected result:

- Response is stored.
- SMS reply is sent through Twilio.
- Timeline updates.

### 3. WhatsApp follow-up

Send WhatsApp message with case ID:

```txt
Case AM-2026-0001. The rumor is spreading in the market now.
```

Expected result:

- Message links to same conversation.
- Risk assessment updates.
- Graph shows connected reports.

### 4. Broadcast

Create broadcast:

```txt
Verified local mediators are checking the water point report. Please avoid sharing unverified claims and wait for updates from the community peace committee.
```

Expected result:

- Broadcast starts as draft.
- Approver approves.
- System queues SMS, WhatsApp, Telegram, and voice deliveries.
- Dashboard shows delivery status.

### 5. Codex proof

Show:

- AGENTS.md.
- Codex prompts.
- Skills folder.
- Parallel branches or worktrees.
- Test results.
- Security review output.
