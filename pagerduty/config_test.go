package pagerduty

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// Test config with an empty token
func TestConfigEmptyToken(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid API token","code":2006}}`))
	}))
	defer server.Close()

	config := Config{
		Token:  "",
		ApiUrl: server.URL,
	}

	if _, err := config.Client(); err == nil {
		t.Fatal("expected error, but got nil")
	}

	select {
	case path := <-requests:
		if path != "/abilities" {
			t.Fatalf("expected request to /abilities, got %q", path)
		}
	default:
		t.Fatal("expected an authentication request")
	}

	select {
	case path := <-requests:
		t.Fatalf("unexpected extra request to %q", path)
	default:
	}
}

// Test config with invalid token but with SkipCredsValidation
func TestConfigSkipCredsValidation(t *testing.T) {
	config := Config{
		Token:               "foo",
		SkipCredsValidation: true,
	}

	if _, err := config.Client(); err != nil {
		t.Fatalf("error: expected the client to not fail: %v", err)
	}
}

// Test config with a custom ApiUrl
func TestConfigCustomApiUrl(t *testing.T) {
	config := Config{
		Token:               "foo",
		ApiUrl:              "https://api.domain.tld",
		SkipCredsValidation: true,
	}

	if _, err := config.Client(); err != nil {
		t.Fatalf("error: expected the client to not fail: %v", err)
	}
}

// Test config with a custom ApiUrl override
func TestConfigCustomApiUrlOverride(t *testing.T) {
	config := Config{
		Token:               "foo",
		ApiUrlOverride:      "https://api.domain-override.tld",
		SkipCredsValidation: true,
	}

	if _, err := config.Client(); err != nil {
		t.Fatalf("error: expected the client to not fail: %v", err)
	}
}

// Test config with a custom AppUrl
func TestConfigCustomAppUrl(t *testing.T) {
	config := Config{
		Token:               "foo",
		AppUrl:              "https://app.domain.tld",
		SkipCredsValidation: true,
	}

	if _, err := config.Client(); err != nil {
		t.Fatalf("error: expected the client to not fail: %v", err)
	}
}

// Test config with InsecureTls setting
func TestConfigInsecureTls(t *testing.T) {
	config := Config{
		Token:               "foo",
		InsecureTls:         true,
		SkipCredsValidation: true,
	}

	if _, err := config.Client(); err != nil {
		t.Fatalf("error: expected the client to not fail: %v", err)
	}
}

func TestConfigDoesNotMutateDefaultHTTPClient(t *testing.T) {
	originalTransport := http.DefaultClient.Transport
	originalTimeout := http.DefaultClient.Timeout

	tests := map[string]func(*Config) error{
		"API client": func(config *Config) error {
			_, err := config.Client()
			return err
		},
		"Slack client": func(config *Config) error {
			_, err := config.SlackClient()
			return err
		},
	}

	for name, configure := range tests {
		t.Run(name, func(t *testing.T) {
			config := &Config{
				Token:               "foo",
				UserToken:           "foo",
				InsecureTls:         true,
				SkipCredsValidation: true,
			}

			if err := configure(config); err != nil {
				t.Fatalf("error: expected the client to not fail: %v", err)
			}
			if http.DefaultClient.Transport != originalTransport {
				t.Fatal("http.DefaultClient.Transport was mutated")
			}
			if http.DefaultClient.Timeout != originalTimeout {
				t.Fatal("http.DefaultClient.Timeout was mutated")
			}
		})
	}
}
