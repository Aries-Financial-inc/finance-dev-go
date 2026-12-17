// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStaticAndFuncTokenProviders(t *testing.T) {
	ctx := context.Background()
	if token, _ := NewStaticTokenProvider("abc").Token(ctx); token != "abc" {
		t.Fatalf("static token = %q", token)
	}
	provider := TokenProviderFunc(func(context.Context) (string, error) { return "next", nil })
	if token, _ := provider.Token(ctx); token != "next" {
		t.Fatalf("func token = %q", token)
	}
	if out := fmt.Sprintf("%v %+v %#v", NewStaticTokenProvider("abc"), NewStaticTokenProvider("abc"), NewStaticTokenProvider("abc")); strings.Contains(out, "abc") {
		t.Fatalf("static provider leaks its token: %s", out)
	}
}

// tokenServer is an OAuth2 token endpoint that counts requests.
func tokenServer(t *testing.T, status int, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Method != http.MethodPost || r.PostForm.Get("grant_type") != "client_credentials" ||
			r.PostForm.Get("client_id") != "client" || r.PostForm.Get("client_secret") != "secret" {
			t.Errorf("unexpected token request %s %v", r.Method, r.PostForm)
		}
		time.Sleep(10 * time.Millisecond) // widen the window for concurrent callers
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestClientCredentialsRefreshIsSerialisedAndCached(t *testing.T) {
	srv, calls := tokenServer(t, http.StatusOK, `{"access_token":"cached-token","expires_in":3600}`)
	provider := NewClientCredentialsTokenProvider(srv.URL, "client", "secret", nil)

	var wg sync.WaitGroup
	results := make([]string, 8)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			token, err := provider.Token(context.Background())
			if err != nil {
				t.Error(err)
			}
			results[i] = token
		}()
	}
	wg.Wait()
	for _, token := range results {
		if token != "cached-token" {
			t.Fatalf("tokens = %v", results)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("token endpoint called %d times, want 1", calls.Load())
	}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		if out := fmt.Sprintf(format, provider); strings.Contains(out, "secret") || strings.Contains(out, "cached-token") {
			t.Fatalf("%s output leaks a credential: %s", format, out)
		}
	}
}

func TestClientCredentialsRefreshesBeforeExpiry(t *testing.T) {
	srv, calls := tokenServer(t, http.StatusOK, `{"access_token":"short","expires_in":"60"}`)
	provider := NewClientCredentialsTokenProvider(srv.URL, "client", "secret", nil)
	now := time.Now()
	provider.now = func() time.Time { return now }

	ctx := context.Background()
	_, _ = provider.Token(ctx)
	now = now.Add(29 * time.Second) // 31s left: still cached
	_, _ = provider.Token(ctx)
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1 while the token is fresh", calls.Load())
	}
	now = now.Add(2 * time.Second) // 29s left: inside the refresh margin
	_, _ = provider.Token(ctx)
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2 after the refresh margin", calls.Load())
	}
}

func TestClientCredentialsFailures(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		text   string
	}{
		"rejected":       {http.StatusUnauthorized, `{"error":"invalid_client"}`, "Client credentials were rejected"},
		"missing token":  {http.StatusOK, `{"expires_in":3600}`, "Unable to obtain"},
		"malformed body": {http.StatusOK, `not json`, "Unable to obtain"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv, _ := tokenServer(t, tc.status, tc.body)
			_, err := NewClientCredentialsTokenProvider(srv.URL, "client", "secret", nil).Token(context.Background())
			if !errors.Is(err, ErrAuthentication) || !strings.Contains(err.Error(), tc.text) {
				t.Fatalf("err = %v", err)
			}
		})
	}

	_, err := NewClientCredentialsTokenProvider("http://127.0.0.1:1/token", "client", "secret", nil).Token(context.Background())
	if !errors.Is(err, ErrAuthentication) {
		t.Fatalf("unreachable endpoint err = %v", err)
	}
}
