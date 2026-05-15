package channels

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidPayload = errors.New("invalid channel payload")

func NormalizeTwilioSMS(values url.Values, raw []byte) (IncomingMessage, error) {
	text := strings.TrimSpace(values.Get("Body"))
	from := strings.TrimSpace(values.Get("From"))
	messageID := firstNonEmpty(values.Get("MessageSid"), values.Get("SmsMessageSid"))
	if text == "" || from == "" {
		return IncomingMessage{}, ErrInvalidPayload
	}

	return IncomingMessage{
		Channel:           ChannelSMS,
		ExternalUserID:    from,
		ExternalMessageID: messageID,
		Text:              text,
		MediaURL:          values.Get("MediaUrl0"),
		Timestamp:         time.Now(),
		RawPayload:        raw,
	}, nil
}

func NormalizeTwilioVoice(values url.Values, raw []byte) (IncomingMessage, error) {
	from := strings.TrimSpace(values.Get("From"))
	text := firstNonEmpty(values.Get("SpeechResult"), values.Get("TranscriptionText"))
	recordingURL := values.Get("RecordingUrl")
	if text == "" && recordingURL != "" {
		text = "Voice recording received for review."
	}
	if from == "" || text == "" {
		return IncomingMessage{}, ErrInvalidPayload
	}

	return IncomingMessage{
		Channel:           ChannelVoice,
		ExternalUserID:    from,
		ExternalMessageID: firstNonEmpty(values.Get("CallSid"), values.Get("RecordingSid")),
		Text:              strings.TrimSpace(text),
		MediaURL:          recordingURL,
		Timestamp:         time.Now(),
		RawPayload:        raw,
	}, nil
}

func NormalizeWhatsAppPayload(raw []byte) (IncomingMessage, error) {
	var payload whatsappPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return IncomingMessage{}, ErrInvalidPayload
	}
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if len(change.Value.Messages) == 0 {
				continue
			}
			message := change.Value.Messages[0]
			text := strings.TrimSpace(message.Text.Body)
			if text == "" {
				text = strings.TrimSpace(message.Button.Text)
			}
			if text == "" || message.From == "" {
				return IncomingMessage{}, ErrInvalidPayload
			}

			timestamp := unixTimestamp(message.Timestamp)
			if timestamp.IsZero() {
				timestamp = time.Now()
			}
			return IncomingMessage{
				Channel:           ChannelWhatsApp,
				ExternalUserID:    message.From,
				ExternalMessageID: message.ID,
				Text:              text,
				LanguageHint:      message.Language.Code,
				Timestamp:         timestamp,
				RawPayload:        raw,
			}, nil
		}
	}
	return IncomingMessage{}, ErrInvalidPayload
}

func NormalizeTelegramPayload(raw []byte) (IncomingMessage, error) {
	var payload telegramPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return IncomingMessage{}, ErrInvalidPayload
	}

	msg := payload.Message
	if msg.MessageID == 0 && payload.EditedMessage.MessageID != 0 {
		msg = payload.EditedMessage
	}

	text := strings.TrimSpace(firstNonEmpty(msg.Text, msg.Caption))
	if text == "" || msg.From.ID == 0 {
		return IncomingMessage{}, ErrInvalidPayload
	}

	location := ""
	if msg.Location.Latitude != 0 || msg.Location.Longitude != 0 {
		location = fmt.Sprintf("%f,%f", msg.Location.Latitude, msg.Location.Longitude)
	}

	return IncomingMessage{
		Channel:           ChannelTelegram,
		ExternalUserID:    strconv.FormatInt(msg.From.ID, 10),
		ExternalMessageID: strconv.Itoa(msg.MessageID),
		Text:              text,
		LocationHint:      location,
		Timestamp:         unixTimestamp(strconv.FormatInt(msg.Date, 10)),
		RawPayload:        raw,
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func unixTimestamp(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds <= 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

type whatsappPayload struct {
	Entry []struct {
		Changes []struct {
			Value struct {
				Messages []struct {
					From      string `json:"from"`
					ID        string `json:"id"`
					Timestamp string `json:"timestamp"`
					Text      struct {
						Body string `json:"body"`
					} `json:"text"`
					Button struct {
						Text string `json:"text"`
					} `json:"button"`
					Language struct {
						Code string `json:"code"`
					} `json:"language"`
				} `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type telegramPayload struct {
	Message       telegramMessage `json:"message"`
	EditedMessage telegramMessage `json:"edited_message"`
}

type telegramMessage struct {
	MessageID int    `json:"message_id"`
	Date      int64  `json:"date"`
	Text      string `json:"text"`
	Caption   string `json:"caption"`
	From      struct {
		ID int64 `json:"id"`
	} `json:"from"`
	Location struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
}
