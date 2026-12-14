// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"math"
	"time"
)

// Production WebSocket endpoints.
const (
	MarketURL  = "wss://api.aries.com/v1/market/ws"
	ChartURL   = "wss://api.aries.com/v1/charts/ws"
	AccountURL = "wss://api.aries.com/v1/accounts/ws"
)

// DefaultTokenURL is the OAuth2 token endpoint used for client-credentials
// tokens when the SDK security does not name one.
const DefaultTokenURL = "https://api.aries.com/v1/oauth2/token"

// Config holds connection settings. Start from DefaultConfig and change the
// fields you need: every duration must be positive.
type Config struct {
	// ConnectTimeout bounds the WebSocket handshake.
	ConnectTimeout time.Duration
	// AuthTimeout bounds the wait for the server's authentication answer.
	AuthTimeout time.Duration
	// RequestTimeout bounds request, subscription and unsubscription
	// round-trips when the caller's context has no earlier deadline.
	RequestTimeout time.Duration
	// PingInterval is the time between keepalive pings.
	PingInterval time.Duration
	// PongTimeout bounds the wait for a pong before the connection is
	// treated as lost.
	PongTimeout time.Duration
	// CloseTimeout bounds the close handshake and goroutine shutdown.
	CloseTimeout time.Duration
	// Reconnect enables automatic reconnection after transient failures.
	Reconnect bool
	// ReplaySubscriptions resends active subscriptions after a reconnect.
	ReplaySubscriptions bool
	// ReconnectInitialDelay is the backoff before the first reconnect attempt.
	ReconnectInitialDelay time.Duration
	// ReconnectMaxDelay caps the exponential reconnect backoff.
	ReconnectMaxDelay time.Duration
	// ReconnectJitter randomises each backoff by ±this fraction (0 to 1).
	ReconnectJitter float64
	// ReconnectMaxAttempts is the number of reconnect attempts before the
	// stream fails with ErrReconnectExhausted.
	ReconnectMaxAttempts int
	// IncomingQueueSize is the number of undelivered events buffered before
	// the stream fails with ErrBackpressure.
	IncomingQueueSize int
	// MaxMessageSize is the largest accepted frame, in bytes.
	MaxMessageSize int64
}

// DefaultConfig returns the default connection settings.
func DefaultConfig() Config {
	return Config{
		ConnectTimeout:        10 * time.Second,
		AuthTimeout:           4 * time.Second,
		RequestTimeout:        10 * time.Second,
		PingInterval:          30 * time.Second,
		PongTimeout:           10 * time.Second,
		CloseTimeout:          10 * time.Second,
		Reconnect:             true,
		ReplaySubscriptions:   true,
		ReconnectInitialDelay: time.Second,
		ReconnectMaxDelay:     60 * time.Second,
		ReconnectJitter:       0.2,
		ReconnectMaxAttempts:  8,
		IncomingQueueSize:     1000,
		MaxMessageSize:        1 << 20,
	}
}

// Validate reports whether the settings are usable. It returns an error
// matching ErrConfiguration otherwise.
func (c Config) Validate() error {
	durations := []struct {
		name  string
		value time.Duration
	}{
		{"ConnectTimeout", c.ConnectTimeout},
		{"AuthTimeout", c.AuthTimeout},
		{"RequestTimeout", c.RequestTimeout},
		{"PingInterval", c.PingInterval},
		{"PongTimeout", c.PongTimeout},
		{"CloseTimeout", c.CloseTimeout},
		{"ReconnectInitialDelay", c.ReconnectInitialDelay},
		{"ReconnectMaxDelay", c.ReconnectMaxDelay},
	}
	for _, d := range durations {
		if d.value <= 0 {
			return configurationError("%s must be positive", d.name)
		}
	}
	if c.ReconnectMaxDelay < c.ReconnectInitialDelay {
		return configurationError("ReconnectMaxDelay must be at least ReconnectInitialDelay")
	}
	if math.IsNaN(c.ReconnectJitter) || c.ReconnectJitter < 0 || c.ReconnectJitter > 1 {
		return configurationError("ReconnectJitter must be between 0 and 1")
	}
	if c.ReconnectMaxAttempts < 1 {
		return configurationError("ReconnectMaxAttempts must be positive")
	}
	if c.IncomingQueueSize < 1 || c.MaxMessageSize < 1 {
		return configurationError("IncomingQueueSize and MaxMessageSize must be positive")
	}
	return nil
}
