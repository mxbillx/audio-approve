package config

import "testing"

// baseEnv — обязательные переменные Common, без которых Parse падает.
func baseEnv() map[string]string {
	return map[string]string{
		"TRANSCODE_TOKEN":   "t",
		"JWT_TOKEN":         "j",
		"S3_ENDPOINT":       "seaweedfs:8333",
		"S3_ACCESS_KEY":     "a",
		"S3_SECRET_KEY":     "s",
		"NATS_TOKEN":        "n",
		"REDIS_PASSWORD":    "rpass",
		"POSTGRES_USER":     "audioapprove",
		"POSTGRES_PASSWORD": "pgpass",
		"POSTGRES_DB":       "audioapprove",
		"MAIL_API_URL":      "https://api.dashamail.com/v2",
		"MAIL_API_KEY":      "key",
	}
}

func TestPostgresConfigDSN(t *testing.T) {
	tests := []struct {
		name string
		cfg  PostgresConfig
		want string
	}{
		{
			name: "обычный пароль и sslmode=disable",
			cfg:  PostgresConfig{Host: "postgres", Port: "5432", User: "audioapprove", Password: "secret", DB: "audioapprove"},
			want: "postgres://audioapprove:secret@postgres:5432/audioapprove?sslmode=disable",
		},
		{
			name: "спецсимволы в пароле экранируются",
			cfg:  PostgresConfig{Host: "postgres", Port: "5432", User: "audioapprove", Password: "p@ss:/w%rd", DB: "audioapprove"},
			want: "postgres://audioapprove:p%40ss%3A%2Fw%25rd@postgres:5432/audioapprove?sslmode=disable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.DSN(); got != tt.want {
				t.Errorf("DSN() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseRedisAndPostgresDefaults(t *testing.T) {
	for k, v := range baseEnv() {
		t.Setenv(k, v)
	}
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_DB", "")
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_PORT", "")

	var cfg Common
	if err := Parse(&cfg); err != nil {
		t.Fatalf("Parse() unexpected error: %v", err)
	}

	if cfg.Redis.Addr != "redis:6379" || cfg.Redis.DB != 0 || cfg.Redis.Password != "rpass" {
		t.Errorf("Redis = %+v, want addr=redis:6379 db=0 password=rpass", cfg.Redis)
	}
	wantDSN := "postgres://audioapprove:pgpass@postgres:5432/audioapprove?sslmode=disable"
	if got := cfg.Postgres.DSN(); got != wantDSN {
		t.Errorf("Postgres.DSN() = %q, want %q", got, wantDSN)
	}
}

func TestParseMailDefaults(t *testing.T) {
	for k, v := range baseEnv() {
		t.Setenv(k, v)
	}
	t.Setenv("MAIL_DRIVER", "")
	t.Setenv("MAIL_SMTP_PORT", "")
	t.Setenv("MAIL_FROM_EMAIL", "")
	t.Setenv("MAIL_FROM_NAME", "")

	var cfg Common
	if err := Parse(&cfg); err != nil {
		t.Fatalf("Parse() unexpected error: %v", err)
	}
	want := MailConfig{
		Driver:    "console",
		APIURL:    "https://api.dashamail.com/v2",
		APIKey:    "key",
		SMTPPort:  465,
		FromEmail: "noreply@audioapprove.ru",
		FromName:  "AudioApprove",
	}
	if cfg.Mail != want {
		t.Errorf("Mail = %+v, want %+v", cfg.Mail, want)
	}
}

// Mail-переменные необязательны глобально: их обязательность решает драйвер
// в pkg/mail.New. Здесь — без API_URL/KEY и SMTP-кредов парсинг проходит.
func TestParseMailVarsOptional(t *testing.T) {
	for k, v := range baseEnv() {
		t.Setenv(k, v)
	}
	for _, k := range []string{"MAIL_API_URL", "MAIL_API_KEY", "MAIL_SMTP_HOST", "MAIL_SMTP_USER", "MAIL_SMTP_PASSWORD"} {
		t.Setenv(k, "")
	}

	var cfg Common
	if err := Parse(&cfg); err != nil {
		t.Fatalf("Parse() unexpected error: %v", err)
	}
	m := cfg.Mail
	if m.APIURL != "" || m.APIKey != "" || m.SMTPHost != "" || m.SMTPUser != "" || m.SMTPPassword != "" {
		t.Errorf("Mail = %+v, want empty provider credentials", m)
	}
}

func TestParseRequiresCredentials(t *testing.T) {
	requiredKeys := []string{
		"REDIS_PASSWORD", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB",
	}
	for _, missing := range requiredKeys {
		t.Run("missing_"+missing, func(t *testing.T) {
			for k, v := range baseEnv() {
				val := v
				if k == missing {
					val = ""
				}
				t.Setenv(k, val)
			}
			var cfg Common
			if err := Parse(&cfg); err == nil {
				t.Errorf("Parse() without %s: err = nil, want error", missing)
			}
		})
	}
}
