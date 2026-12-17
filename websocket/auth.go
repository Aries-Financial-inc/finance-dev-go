// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// TokenProvider supplies the OAuth2 access token sent in the WebSocket auth
// message. It is called when a connection opens, after each reconnect and
// whenever the server asks for a fresh token (refreshAuth), so return a
// current token each time. A returned error fails the connection with
// ErrAuthentication.
type TokenProvider interface {
	Token(ctx context.Context) (string, error)
}

// TokenProviderFunc adapts a function to TokenProvider. Use it to supply
// tokens that you refresh yourself, for example through Authorization Code
// or PKCE refresh tokens.
type TokenProviderFunc func(ctx context.Context) (string, error)

// Token calls f.
func (f TokenProviderFunc) Token(ctx context.Context) (string, error) {
	return f(ctx)
}

// StaticTokenProvider always returns the same token. A static token cannot be
// refreshed: supply a TokenProviderFunc when tokens need renewal.
type StaticTokenProvider struct {
	token string
}

// NewStaticTokenProvider returns a provider for a fixed access token.
func NewStaticTokenProvider(token string) *StaticTokenProvider {
	return &StaticTokenProvider{token: token}
}

// Token returns the fixed token.
func (p *StaticTokenProvider) Token(context.Context) (string, error) {
	return p.token, nil
}

// String hides the token from formatted output.
func (p *StaticTokenProvider) String() string { return "StaticTokenProvider{token:[REDACTED]}" }

// GoString hides the token from %#v output.
func (p *StaticTokenProvider) GoString() string { return p.String() }

// HTTPDoer is the subset of *http.Client used to request tokens.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// tokenRefreshMargin is how long before expiry a cached token is replaced.
const tokenRefreshMargin = 30 * time.Second

// tokenRequestTimeout bounds a single token request.
const tokenRequestTimeout = 15 * time.Second

// ClientCredentialsTokenProvider obtains tokens with the OAuth2 client
// credentials grant and caches each one until shortly before it expires.
// Concurrent callers share a single token request.
//
// Client credentials are for personal clients. Partner and business clients
// should supply a token obtained through Authorization Code or PKCE instead.
type ClientCredentialsTokenProvider struct {
	tokenURL     string
	clientID     string
	clientSecret string
	client       HTTPDoer

	mu      sync.Mutex
	token   string
	expires time.Time
	now     func() time.Time
}

// NewClientCredentialsTokenProvider returns a provider that requests tokens
// from tokenURL. A nil client uses http.DefaultClient.
func NewClientCredentialsTokenProvider(tokenURL, clientID, clientSecret string, client HTTPDoer) *ClientCredentialsTokenProvider {
	if client == nil {
		client = http.DefaultClient
	}
	return &ClientCredentialsTokenProvider{
		tokenURL:     tokenURL,
		clientID:     clientID,
		clientSecret: clientSecret,
		client:       client,
		now:          time.Now,
	}
}

// TokenURL returns the token endpoint the provider calls.
func (p *ClientCredentialsTokenProvider) TokenURL() string { return p.tokenURL }

// ClientID returns the OAuth2 client ID.
func (p *ClientCredentialsTokenProvider) ClientID() string { return p.clientID }

// String hides the client secret and cached token from formatted output.
func (p *ClientCredentialsTokenProvider) String() string {
	return fmt.Sprintf("ClientCredentialsTokenProvider{tokenURL:%q, clientID:%q, clientSecret:[REDACTED]}", p.tokenURL, p.clientID)
}

// GoString hides the client secret and cached token from %#v output.
func (p *ClientCredentialsTokenProvider) GoString() string { return p.String() }

// Token returns the cached token, or requests a new one when none is cached
// or the cached one expires within 30 seconds.
func (p *ClientCredentialsTokenProvider) Token(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.token != "" && p.now().Before(p.expires.Add(-tokenRefreshMargin)) {
		return p.token, nil
	}
	token, lifetime, err := p.fetch(ctx)
	if err != nil {
		return "", err
	}
	p.token = token
	p.expires = p.now().Add(lifetime)
	return token, nil
}

func (p *ClientCredentialsTokenProvider) fetch(ctx context.Context) (string, time.Duration, error) {
	unavailable := func(cause error) error {
		return authenticationError("Unable to obtain websocket access token", cause)
	}
	ctx, cancel := context.WithTimeout(ctx, tokenRequestTimeout)
	defer cancel()

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", 0, unavailable(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	res, err := p.client.Do(req)
	if err != nil {
		return "", 0, unavailable(err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return "", 0, authenticationError("Client credentials were rejected. For partner/business clients, supply a token obtained through Authorization Code or PKCE.", nil)
	}

	var body struct {
		AccessToken string          `json:"access_token"`
		ExpiresIn   json.RawMessage `json:"expires_in"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return "", 0, unavailable(err)
	}
	if body.AccessToken == "" {
		return "", 0, unavailable(nil)
	}
	lifetime := time.Hour
	if seconds, ok := parseSeconds(body.ExpiresIn); ok {
		lifetime = time.Duration(seconds * float64(time.Second))
	}
	return body.AccessToken, lifetime, nil
}

// parseSeconds accepts expires_in as a JSON number or a numeric string.
func parseSeconds(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 || isJSONNull(raw) {
		return 0, false
	}
	var number float64
	if json.Unmarshal(raw, &number) == nil {
		return number, true
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		if number, err := strconv.ParseFloat(text, 64); err == nil {
			return number, true
		}
	}
	return 0, false
}
