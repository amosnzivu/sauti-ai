package config

import "os"

type Config struct {
	AppEnv                 string
	Port                   string
	PublicBaseURL          string
	DatabaseURL            string
	RedisURL               string
	OpenAIAPIKey           string
	OpenAIModel            string
	OpenAIBaseURL          string
	WhatsAppVerifyToken    string
	WhatsAppAppSecret      string
	TwilioWebhookAuthToken string
}

func Load() Config {
	return Config{
		AppEnv:                 env("APP_ENV", "development"),
		Port:                   env("PORT", "8085"),
		PublicBaseURL:          env("PUBLIC_BASE_URL", "http://localhost:8085"),
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		RedisURL:               os.Getenv("REDIS_URL"),
		OpenAIAPIKey:           os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:            env("OPENAI_MODEL", "gpt-4o-mini"),
		OpenAIBaseURL:          env("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		WhatsAppVerifyToken:    os.Getenv("WHATSAPP_VERIFY_TOKEN"),
		WhatsAppAppSecret:      os.Getenv("WHATSAPP_APP_SECRET"),
		TwilioWebhookAuthToken: os.Getenv("TWILIO_AUTH_TOKEN"),
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
