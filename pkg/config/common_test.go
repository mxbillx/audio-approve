package config

import "testing"

func TestPostgresConfigDSN(t *testing.T) {
	tests := []struct {
		name string
		cfg  PostgresConfig
		want string
	}{
		{
			name: "обычный пароль и sslmode=disable",
			cfg:  PostgresConfig{Host: "postgres", Port: "5432", User: "wavesync", Password: "secret", DB: "wavesync"},
			want: "postgres://wavesync:secret@postgres:5432/wavesync?sslmode=disable",
		},
		{
			name: "спецсимволы в пароле экранируются",
			cfg:  PostgresConfig{Host: "postgres", Port: "5432", User: "wavesync", Password: "p@ss:/w%rd", DB: "wavesync"},
			want: "postgres://wavesync:p%40ss%3A%2Fw%25rd@postgres:5432/wavesync?sslmode=disable",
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
	t.Setenv("UPLOAD_TOKEN", "u")
	t.Setenv("JWT_TOKEN", "j")
	t.Setenv("S3_ENDPOINT", "seaweedfs:8333")
	t.Setenv("S3_ACCESS_KEY", "a")
	t.Setenv("S3_SECRET_KEY", "s")
	t.Setenv("NATS_TOKEN", "n")
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_DB", "")
	t.Setenv("REDIS_PASSWORD", "rpass")
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_PORT", "")
	t.Setenv("POSTGRES_USER", "wavesync")
	t.Setenv("POSTGRES_PASSWORD", "pgpass")
	t.Setenv("POSTGRES_DB", "wavesync")

	var cfg Common
	if err := Parse(&cfg); err != nil {
		t.Fatalf("Parse() unexpected error: %v", err)
	}

	if cfg.Redis.Addr != "redis:6379" || cfg.Redis.DB != 0 || cfg.Redis.Password != "rpass" {
		t.Errorf("Redis = %+v, want addr=redis:6379 db=0 password=rpass", cfg.Redis)
	}
	wantDSN := "postgres://wavesync:pgpass@postgres:5432/wavesync?sslmode=disable"
	if got := cfg.Postgres.DSN(); got != wantDSN {
		t.Errorf("Postgres.DSN() = %q, want %q", got, wantDSN)
	}
}

func TestParseRequiresRedisAndPostgresCredentials(t *testing.T) {
	base := map[string]string{
		"UPLOAD_TOKEN":      "u",
		"JWT_TOKEN":         "j",
		"S3_ENDPOINT":       "seaweedfs:8333",
		"S3_ACCESS_KEY":     "a",
		"S3_SECRET_KEY":     "s",
		"NATS_TOKEN":        "n",
		"REDIS_PASSWORD":    "rpass",
		"POSTGRES_USER":     "wavesync",
		"POSTGRES_PASSWORD": "pgpass",
		"POSTGRES_DB":       "wavesync",
	}

	requiredKeys := []string{"REDIS_PASSWORD", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB"}
	for _, missing := range requiredKeys {
		t.Run("missing_"+missing, func(t *testing.T) {
			for k, v := range base {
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
