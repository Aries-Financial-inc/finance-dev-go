// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestDefaultConfigIsValid(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestConfigValidatesBounds(t *testing.T) {
	cases := map[string]func(*Config){
		"zero auth timeout":     func(c *Config) { c.AuthTimeout = 0 },
		"negative ping":         func(c *Config) { c.PingInterval = -time.Second },
		"jitter above one":      func(c *Config) { c.ReconnectJitter = 2 },
		"negative jitter":       func(c *Config) { c.ReconnectJitter = -0.1 },
		"NaN jitter":            func(c *Config) { c.ReconnectJitter = math.NaN() },
		"max below initial":     func(c *Config) { c.ReconnectMaxDelay = c.ReconnectInitialDelay / 2 },
		"zero queue":            func(c *Config) { c.IncomingQueueSize = 0 },
		"zero message size":     func(c *Config) { c.MaxMessageSize = 0 },
		"zero reconnect tries":  func(c *Config) { c.ReconnectMaxAttempts = 0 },
		"unset struct literals": func(c *Config) { *c = Config{PingInterval: time.Second} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			cfg := DefaultConfig()
			mutate(&cfg)
			if err := cfg.Validate(); !errors.Is(err, ErrConfiguration) {
				t.Fatalf("err = %v, want ErrConfiguration", err)
			}
		})
	}
}

func TestNewConnRejectsInvalidConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.AuthTimeout = 0
	if _, err := NewConn("ws://localhost", NewStaticTokenProvider("t"), &cfg); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("err = %v", err)
	}
	if _, err := NewConn("ws://localhost", nil, nil); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("nil provider err = %v", err)
	}
}

func TestBackoffIsExponentialCappedAndJittered(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ReconnectInitialDelay = time.Second
	cfg.ReconnectMaxDelay = 5 * time.Second
	cfg.ReconnectJitter = 0
	conn, err := NewConn("ws://localhost", NewStaticTokenProvider("t"), &cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 5 * time.Second, 5 * time.Second}
	for attempt, expected := range want {
		if got := conn.backoff(attempt); got != expected {
			t.Errorf("attempt %d: backoff %v, want %v", attempt, got, expected)
		}
	}

	conn.cfg.ReconnectJitter = 0.2
	for range 100 {
		if got := conn.backoff(0); got < 800*time.Millisecond || got > 1200*time.Millisecond {
			t.Fatalf("jittered backoff %v outside ±20%%", got)
		}
	}
}
