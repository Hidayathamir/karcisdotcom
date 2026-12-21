package config

import (
	"os"
	"strconv"
	"strings"
)

// The reason overrides use an explicit env list is because automatic env binding would let an unrelated variable silently replace a file value.
func applyEnvOverrides(c *Config) {
	// The reason EMAIL_VERIFICATION_URL is resolved here, before the derived-origin fallback, is because an explicit env value must win even when the config file also carries a full URL.
	if value := strings.TrimSpace(os.Getenv("EMAIL_VERIFICATION_URL")); value != "" {
		c.Set(EmailVerificationURL, value)
		c.Set(EmailVerificationURLEnvSet, true)
	}

	// The reason an emptied CORS_ALLOWED_ORIGINS clears the file value is because Compose forwards an explicit empty string, and only an explicit clear may fail closed here.
	if value, present := os.LookupEnv("CORS_ALLOWED_ORIGINS"); present && strings.TrimSpace(value) == "" {
		c.Set(WebCORSAllowedOrigins, "")
	}

	for _, override := range []struct{ env, key string }{
		{"DATABASE_HOST", DatabaseHost},
		{"DATABASE_USERNAME", DatabaseUsername},
		{"DATABASE_PASSWORD", DatabasePassword},
		{"DATABASE_NAME", DatabaseName},
		{"REDIS_HOST", RedisHost},
		{"KAFKA_BOOTSTRAP_SERVERS", KafkaBootstrapServers},
		{"EMAIL_SMTP_HOST", EmailSMTPHost},
		{"APP_EXTERNAL_URL", AppExternalURL},
		{"TELEMETRY_OTLP_ENDPOINT", TelemetryOTLPEndpoint},
		{"WEB_PORT", WebPort},
		{"CORS_ALLOWED_ORIGINS", WebCORSAllowedOrigins},
	} {
		if value := strings.TrimSpace(os.Getenv(override.env)); value != "" {
			c.Set(override.key, value)
		}
	}

	for _, override := range []struct{ env, key string }{
		{"DATABASE_PORT", DatabasePort},
		{"REDIS_PORT", RedisPort},
		{"EMAIL_SMTP_PORT", EmailSMTPPort},
	} {
		value := strings.TrimSpace(os.Getenv(override.env))
		if value == "" {
			continue
		}
		port, err := strconv.Atoi(value)
		if err != nil {
			panic("invalid port env " + override.env + "=" + value + ": " + err.Error())
		}
		c.Set(override.key, port)
	}
}
