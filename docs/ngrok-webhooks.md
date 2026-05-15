# Ngrok Webhook Testing

Use this flow to receive real SMS, voice, and WhatsApp messages from phones while running the API locally.

## 1. Start the API

```bash
PORT=8085 \
PUBLIC_BASE_URL=https://YOUR-NGROK-DOMAIN.ngrok-free.app \
WHATSAPP_VERIFY_TOKEN=choose-a-verify-token \
go run ./cmd/api
```

Optional production-style validation:

```bash
TWILIO_AUTH_TOKEN=your-twilio-auth-token
WHATSAPP_APP_SECRET=your-meta-app-secret
```

When these secrets are set, webhook signatures are validated. For quick local testing, leave them unset.

## 2. Start ngrok

```bash
ngrok http 8085
```

Copy the HTTPS forwarding URL and use it as `PUBLIC_BASE_URL`.

## 3. Twilio phone number webhooks

In the Twilio Console, configure your phone number:

```txt
Messaging webhook:
POST https://YOUR-NGROK-DOMAIN.ngrok-free.app/webhooks/twilio/sms

Voice webhook:
POST https://YOUR-NGROK-DOMAIN.ngrok-free.app/webhooks/twilio/voice
```

Voice calls are answered with TwiML. The caller is asked to speak their safety concern, Twilio sends the speech result back to the same endpoint, and sauti AI creates an anonymous report.

## 4. WhatsApp Cloud API webhooks

In Meta Developers, configure:

```txt
Callback URL:
https://YOUR-NGROK-DOMAIN.ngrok-free.app/webhooks/whatsapp

Verify token:
same value as WHATSAPP_VERIFY_TOKEN
```

Subscribe to the `messages` webhook field. Text messages sent to the WhatsApp test/business number will be normalized into reports.

## 5. Dashboard

Open:

```txt
http://localhost:5173/
```

The dashboard refreshes live reports every five seconds. Use:

```txt
mediator@sauti.ai
peace-demo
```

## Notes

- Reporter phone numbers and chat IDs are hashed before identity matching.
- The dashboard never displays raw phone numbers or chat IDs.
- Twilio SMS receives a short TwiML acknowledgement.
- WhatsApp status-only webhook events are acknowledged and ignored.
- Actual outbound replies still require real provider sender implementations and credentials.
