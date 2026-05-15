package channels

import (
	"net/url"
	"testing"
)

func TestNormalizeTwilioSMS(t *testing.T) {
	values := url.Values{
		"From":       {"+15551234567"},
		"Body":       {"There is tension near the water point"},
		"MessageSid": {"SM123"},
	}

	msg, err := NormalizeTwilioSMS(values, []byte(values.Encode()))
	if err != nil {
		t.Fatalf("normalize SMS: %v", err)
	}
	if msg.Channel != ChannelSMS {
		t.Fatalf("expected sms channel, got %q", msg.Channel)
	}
	if msg.ExternalUserID != "+15551234567" {
		t.Fatalf("unexpected external user id: %q", msg.ExternalUserID)
	}
	if msg.Text != "There is tension near the water point" {
		t.Fatalf("unexpected text: %q", msg.Text)
	}
}

func TestNormalizeTwilioVoiceTranscript(t *testing.T) {
	values := url.Values{
		"From":         {"+15551234567"},
		"CallSid":      {"CA123"},
		"SpeechResult": {"People are gathering near the market"},
		"RecordingUrl": {"https://api.twilio.com/recording.wav"},
	}

	msg, err := NormalizeTwilioVoice(values, []byte(values.Encode()))
	if err != nil {
		t.Fatalf("normalize voice: %v", err)
	}
	if msg.Channel != ChannelVoice {
		t.Fatalf("expected voice channel, got %q", msg.Channel)
	}
	if msg.Text != "People are gathering near the market" {
		t.Fatalf("unexpected text: %q", msg.Text)
	}
	if msg.MediaURL == "" {
		t.Fatal("expected recording URL")
	}
}

func TestNormalizeWhatsAppPayload(t *testing.T) {
	raw := []byte(`{
		"entry": [{
			"changes": [{
				"value": {
					"messages": [{
						"from": "254700000001",
						"id": "wamid.123",
						"timestamp": "1760000000",
						"text": {"body": "Rumor spreading about the water point"}
					}]
				}
			}]
		}]
	}`)

	msg, err := NormalizeWhatsAppPayload(raw)
	if err != nil {
		t.Fatalf("normalize WhatsApp: %v", err)
	}
	if msg.Channel != ChannelWhatsApp {
		t.Fatalf("expected whatsapp channel, got %q", msg.Channel)
	}
	if msg.ExternalMessageID != "wamid.123" {
		t.Fatalf("unexpected message id: %q", msg.ExternalMessageID)
	}
	if msg.Text != "Rumor spreading about the water point" {
		t.Fatalf("unexpected text: %q", msg.Text)
	}
}

func TestNormalizeTelegramPayload(t *testing.T) {
	raw := []byte(`{
		"message": {
			"message_id": 42,
			"date": 1760000000,
			"from": {"id": 12345},
			"text": "There may be a fight near the market",
			"location": {"latitude": -1.2921, "longitude": 36.8219}
		}
	}`)

	msg, err := NormalizeTelegramPayload(raw)
	if err != nil {
		t.Fatalf("normalize Telegram: %v", err)
	}
	if msg.Channel != ChannelTelegram {
		t.Fatalf("expected telegram channel, got %q", msg.Channel)
	}
	if msg.ExternalUserID != "12345" {
		t.Fatalf("unexpected external user id: %q", msg.ExternalUserID)
	}
	if msg.LocationHint == "" {
		t.Fatal("expected location hint")
	}
}
