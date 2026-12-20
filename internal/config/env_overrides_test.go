package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
)

func TestConfig_EnvOverridesDockerHosts(t *testing.T) {
	t.Setenv("DATABASE_HOST", "postgres")
	t.Setenv("DATABASE_PORT", "5432")
	t.Setenv("REDIS_HOST", "redis")
	t.Setenv("KAFKA_BOOTSTRAP_SERVERS", "kafka:29092")
	t.Setenv("EMAIL_SMTP_HOST", "mailpit")
	t.Setenv("APP_EXTERNAL_URL", "http://localhost:23001")
	t.Setenv("TELEMETRY_OTLP_ENDPOINT", "lgtm:4317")

	cfg := config.NewConfig()

	assert.Equal(t, "postgres", cfg.GetDatabaseHost())
	assert.Equal(t, 5432, cfg.GetDatabasePort())
	assert.Equal(t, "redis", cfg.GetRedisHost())
	assert.Equal(t, "kafka:29092", cfg.GetKafkaBootstrapServers())
	assert.Equal(t, "mailpit", cfg.GetEmailSMTPHost())
	assert.Equal(t, "http://localhost:23001/api/users/_verify_email", cfg.GetEmailVerificationURL())
	assert.Equal(t, "lgtm:4317", cfg.GetTelemetryOTLPEndpoint())
}

func TestConfig_ExplicitEmailURLWins(t *testing.T) {
	t.Setenv("EMAIL_VERIFICATION_URL", "https://example.com/custom-verify")
	t.Setenv("APP_EXTERNAL_URL", "http://localhost:23001")
	cfg := config.NewConfig()
	assert.Equal(t, "https://example.com/custom-verify", cfg.GetEmailVerificationURL())
}

func TestConfig_FileEmailURLYieldsToDerivedOrigin(t *testing.T) {
	cfg := config.NewConfig()
	cfg.Set(config.AppExternalURL, "http://localhost:23001")
	cfg.Set(config.EmailVerificationURL, "http://localhost:3000/api/users/_verify_email")
	assert.Equal(t, "http://localhost:23001/api/users/_verify_email", cfg.GetEmailVerificationURL())
}

func TestConfig_NewConfigPanicsOnBadOrigin(t *testing.T) {
	t.Setenv("APP_EXTERNAL_URL", "http://localhost:23001/app")
	assert.Panics(t, func() { _ = config.NewConfig() })
}
