// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"net/http"
	"sync"

	"github.com/Aries-financial-inc/finance-dev-go/models/components"
)

// SDK is the WebSocket namespace of the Aries SDK, available as
// FinanceDev.WebSocket(). Each resource opens authenticated streams to one
// endpoint.
type SDK struct {
	// Market streams quotes, trades, Level 2, Time & Sales and greeks.
	Market *MarketResource
	// Chart streams TradingView-shaped chart updates.
	Chart *ChartResource
	// Account streams account, P&L, watchlist and news events.
	Account *AccountResource

	settings *sdkSettings
}

type sdkSettings struct {
	security   func(context.Context) (any, error)
	httpClient HTTPDoer
	userAgent  string

	mu       sync.Mutex
	provider *ClientCredentialsTokenProvider
}

// SDKOption configures New.
type SDKOption func(*sdkSettings)

// WithSecuritySource supplies the SDK security, a components.Security, used
// to obtain client-credentials tokens when a stream is opened without an
// access token or token provider.
func WithSecuritySource(source func(context.Context) (any, error)) SDKOption {
	return func(s *sdkSettings) { s.security = source }
}

// WithSecurity supplies fixed SDK security. See WithSecuritySource.
func WithSecurity(security components.Security) SDKOption {
	return WithSecuritySource(func(context.Context) (any, error) { return security, nil })
}

// WithTokenHTTPClient sets the HTTP client used to request client-credentials
// tokens.
func WithTokenHTTPClient(client HTTPDoer) SDKOption {
	return func(s *sdkSettings) { s.httpClient = client }
}

// WithUserAgent sets the User-Agent header of WebSocket handshakes.
func WithUserAgent(userAgent string) SDKOption {
	return func(s *sdkSettings) { s.userAgent = userAgent }
}

// New returns the WebSocket namespace. FinanceDev creates one for you as
// FinanceDev.WebSocket(), sharing its security and HTTP client.
func New(opts ...SDKOption) *SDK {
	settings := &sdkSettings{}
	for _, opt := range opts {
		opt(settings)
	}
	return &SDK{
		Market:   &MarketResource{resource{endpoint: MarketURL, settings: settings}},
		Chart:    &ChartResource{resource{endpoint: ChartURL, settings: settings}},
		Account:  &AccountResource{resource{endpoint: AccountURL, settings: settings}},
		settings: settings,
	}
}

// ConnectOption configures a stream opened by a resource's Connect method.
type ConnectOption func(*connectOptions)

type connectOptions struct {
	accessToken    string
	hasAccessToken bool
	provider       TokenProvider
	url            string
	config         *Config
	connOptions    []ConnOption
}

// WithAccessToken authenticates with a fixed OAuth2 access token, for
// example one obtained through Authorization Code or PKCE. A fixed token
// cannot be refreshed: use WithTokenProvider when tokens need renewal. Do
// not combine with WithTokenProvider.
func WithAccessToken(token string) ConnectOption {
	return func(o *connectOptions) {
		o.accessToken = token
		o.hasAccessToken = true
	}
}

// WithTokenProvider authenticates with tokens from provider, which is called
// again on every reconnect and refreshAuth. Do not combine with
// WithAccessToken.
func WithTokenProvider(provider TokenProvider) ConnectOption {
	return func(o *connectOptions) { o.provider = provider }
}

// WithURL overrides the endpoint URL, for example to reach a test server.
func WithURL(url string) ConnectOption {
	return func(o *connectOptions) { o.url = url }
}

// WithConfig sets the connection settings. Start from DefaultConfig.
func WithConfig(cfg Config) ConnectOption {
	return func(o *connectOptions) { o.config = &cfg }
}

// WithConnOptions applies lower-level connection options, such as
// WithHTTPHeader or WithHTTPClient.
func WithConnOptions(opts ...ConnOption) ConnectOption {
	return func(o *connectOptions) { o.connOptions = append(o.connOptions, opts...) }
}

// resource is the shared part of the endpoint resources.
type resource struct {
	endpoint string
	settings *sdkSettings
}

// Endpoint returns the default URL of the resource's endpoint.
func (r resource) Endpoint() string { return r.endpoint }

// tokenProvider resolves how a stream authenticates: an explicit access
// token, an explicit provider, or client credentials from the SDK security.
func (r resource) tokenProvider(ctx context.Context, o connectOptions) (TokenProvider, error) {
	if o.hasAccessToken && o.provider != nil {
		return nil, authenticationError("Supply either an access token or a token provider, not both", nil)
	}
	if o.hasAccessToken {
		if o.accessToken == "" {
			return nil, authenticationError("access token must be a non-empty string", nil)
		}
		return NewStaticTokenProvider(o.accessToken), nil
	}
	if o.provider != nil {
		return o.provider, nil
	}
	return r.settings.clientCredentials(ctx)
}

// clientCredentials returns a client-credentials provider for the SDK
// security, shared by every stream with the same credentials.
func (s *sdkSettings) clientCredentials(ctx context.Context) (TokenProvider, error) {
	missing := authenticationError("Supply an access token or token provider, or configure the SDK with a client ID and client secret", nil)
	if s == nil || s.security == nil {
		return nil, missing
	}
	value, err := s.security(ctx)
	if err != nil {
		return nil, authenticationError("Unable to read SDK security", err)
	}
	var security components.Security
	switch v := value.(type) {
	case components.Security:
		security = v
	case *components.Security:
		if v != nil {
			security = *v
		}
	}
	clientID := deref(security.ClientID)
	clientSecret := deref(security.ClientSecret)
	if clientID == "" || clientSecret == "" {
		return nil, missing
	}
	tokenURL := deref(security.TokenURL)
	if tokenURL == "" {
		tokenURL = DefaultTokenURL
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if p := s.provider; p != nil && p.tokenURL == tokenURL && p.clientID == clientID && p.clientSecret == clientSecret {
		return p, nil
	}
	s.provider = NewClientCredentialsTokenProvider(tokenURL, clientID, clientSecret, s.httpClient)
	return s.provider, nil
}

// connect opens and authenticates a connection for the resource.
func (r resource) connect(ctx context.Context, opts []ConnectOption) (*Conn, error) {
	var o connectOptions
	for _, opt := range opts {
		opt(&o)
	}
	provider, err := r.tokenProvider(ctx, o)
	if err != nil {
		return nil, err
	}
	url := r.endpoint
	if o.url != "" {
		url = o.url
	}
	var connOptions []ConnOption
	if r.settings != nil && r.settings.userAgent != "" {
		connOptions = append(connOptions, WithHTTPHeader(http.Header{"User-Agent": {r.settings.userAgent}}))
	}
	connOptions = append(connOptions, o.connOptions...)
	conn, err := NewConn(url, provider, o.config, connOptions...)
	if err != nil {
		return nil, err
	}
	if err := conn.Connect(ctx); err != nil {
		return nil, err
	}
	return conn, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
