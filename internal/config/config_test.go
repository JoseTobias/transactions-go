package config

import (
	"os"
	"testing"
)

var validEnvironment = []struct {
	key   string
	value string
}{
	{
		key:   "APP_PORT",
		value: "8080",
	},
	{
		key:   "POSTGRES_PORT",
		value: "5432",
	},
	{
		key:   "POSTGRES_HOST",
		value: "localhost",
	},
	{
		key:   "POSTGRES_USER",
		value: "test",
	},
	{
		key:   "POSTGRES_PASSWORD",
		value: "test",
	},
	{
		key:   "POSTGRES_DB",
		value: "transactions",
	},
	{
		key:   "POSTGRES_SSLMODE",
		value: "disable",
	},
}

func isolateConfig(t *testing.T) {
	t.Helper()

	t.Chdir(t.TempDir())

	for _, variable := range validEnvironment {
		t.Setenv(variable.key, "")

		if err := os.Unsetenv(variable.key); err != nil {
			t.Fatalf("failed to unset %s: %v", variable.key, err)
		}
	}
}

func setValidConfig(t *testing.T) {
	t.Helper()

	for _, variable := range validEnvironment {
		t.Setenv(variable.key, variable.value)
	}
}

func TestLoad(t *testing.T) {
	t.Run("without file", func(t *testing.T) {
		isolateConfig(t)
		setValidConfig(t)

		cfg, err := Load()
		if err != nil {
			t.Fatalf("failed to load configuration: %v", err)
		}

		if cfg == nil {
			t.Fatal("expected configuration, got nil")
		}

		if cfg.AppPort != 8080 {
			t.Errorf("expected application port 8080, got %d", cfg.AppPort)
		}

		if cfg.DB.Port != 5432 {
			t.Errorf("expected database port 5432, got %d", cfg.DB.Port)
		}
	})

	t.Run("environment takes precedence over dotenv file", func(t *testing.T) {
		isolateConfig(t)

		content := `APP_PORT=1234
POSTGRES_PORT=5432
POSTGRES_HOST=localhost
POSTGRES_USER=test
POSTGRES_PASSWORD=test
POSTGRES_DB=transactions
POSTGRES_SSLMODE=disable
`

		err := os.WriteFile(
			".env",
			[]byte(content),
			0600,
		)
		if err != nil {
			t.Fatalf("failed to create dotenv file: %v", err)
		}

		t.Setenv("APP_PORT", "8080")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("failed to load configuration: %v", err)
		}

		if cfg == nil {
			t.Fatal("expected configuration, got nil")
		}

		if cfg.AppPort != 8080 {
			t.Errorf("expected application port 8080, got %d", cfg.AppPort)
		}

		if cfg.DB.Host != "localhost" {
			t.Errorf("expected database host localhost, got %q", cfg.DB.Host)
		}
	})

	t.Run("invalid file", func(t *testing.T) {
		isolateConfig(t)
		setValidConfig(t)

		err := os.WriteFile(
			".env",
			[]byte(`APP_PORT="unterminated`),
			0600,
		)
		if err != nil {
			t.Fatalf("failed to create dotenv file: %v", err)
		}

		cfg, err := Load()

		if err == nil {
			t.Fatal("expected invalid dotenv file error")
		}

		if cfg != nil {
			t.Error("expected nil configuration")
		}

		if err.Error() != "failed to load .env file" {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	for _, variable := range validEnvironment {
		t.Run("missing "+variable.key, func(t *testing.T) {
			isolateConfig(t)
			setValidConfig(t)

			if err := os.Unsetenv(variable.key); err != nil {
				t.Fatalf("failed to unset %s: %v", variable.key, err)
			}

			cfg, err := Load()

			if err == nil {
				t.Fatalf("expected error for missing %s", variable.key)
			}

			if cfg != nil {
				t.Error("expected nil configuration")
			}
		})
	}

	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty database host",
			input: "",
		},
		{
			name:  "whitespace only database host",
			input: "   ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateConfig(t)
			setValidConfig(t)
			t.Setenv("POSTGRES_HOST", tt.input)

			cfg, err := Load()

			if err == nil {
				t.Fatalf("expected error for database host %q", tt.input)
			}

			if cfg != nil {
				t.Error("expected nil configuration")
			}
		})
	}
}

func TestParsePort(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      int
		wantError bool
	}{
		{
			name:  "valid port",
			input: "8080",
			want:  8080,
		},
		{
			name:  "minimum port",
			input: "1",
			want:  1,
		},
		{
			name:  "maximum port",
			input: "65535",
			want:  65535,
		},
		{
			name:      "zero port",
			input:     "0",
			wantError: true,
		},
		{
			name:      "negative port",
			input:     "-1",
			wantError: true,
		},
		{
			name:      "port above maximum",
			input:     "65536",
			wantError: true,
		},
		{
			name:      "decimal port",
			input:     "1.5",
			wantError: true,
		},
		{
			name:      "non-numeric port",
			input:     "abc",
			wantError: true,
		},
		{
			name:      "empty port",
			input:     "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_PORT", tt.input)

			port, err := parsePort("TEST_PORT")

			if tt.wantError && err == nil {
				t.Errorf("expected error for port %q", tt.input)
			}

			if !tt.wantError && err != nil {
				t.Errorf("failed to parse port %q: %v", tt.input, err)
			}

			if port != tt.want {
				t.Errorf("expected port %d, got %d", tt.want, port)
			}
		})
	}
}
