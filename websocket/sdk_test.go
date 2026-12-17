// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"errors"
	"testing"

	"github.com/Aries-Financial-inc/finance-dev-go/models/components"
)

func strPtr(s string) *string { return &s }

func TestResourcesUseProductionEndpoints(t *testing.T) {
	sdk := New()
	if sdk.Market.Endpoint() != MarketURL || sdk.Chart.Endpoint() != ChartURL || sdk.Account.Endpoint() != AccountURL {
		t.Fatalf("endpoints %s %s %s", sdk.Market.Endpoint(), sdk.Chart.Endpoint(), sdk.Account.Endpoint())
	}
}

func TestClientCredentialsComeFromSDKSecurity(t *testing.T) {
	sdk := New(WithSecurity(components.Security{ClientID: strPtr("client"), ClientSecret: strPtr("secret")}))
	ctx := context.Background()
	provider, err := sdk.Market.tokenProvider(ctx, connectOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cc, ok := provider.(*ClientCredentialsTokenProvider)
	if !ok || cc.ClientID() != "client" || cc.TokenURL() != DefaultTokenURL {
		t.Fatalf("provider = %v", provider)
	}
	again, _ := sdk.Account.tokenProvider(ctx, connectOptions{})
	if again != provider {
		t.Fatal("streams with the same credentials must share a token cache")
	}

	explicit, _ := sdk.Market.tokenProvider(ctx, connectOptions{accessToken: "tok", hasAccessToken: true})
	if _, ok := explicit.(*StaticTokenProvider); !ok {
		t.Fatalf("an access token must take precedence over SDK security: %T", explicit)
	}
}

func TestSecuritySourceVariants(t *testing.T) {
	ctx := context.Background()
	custom := components.Security{ClientID: strPtr("c"), ClientSecret: strPtr("s"), TokenURL: strPtr("https://tokens.example/oauth")}
	sdk := New(WithSecuritySource(func(context.Context) (any, error) { return &custom, nil }))
	provider, err := sdk.Chart.tokenProvider(ctx, connectOptions{})
	if err != nil || provider.(*ClientCredentialsTokenProvider).TokenURL() != "https://tokens.example/oauth" {
		t.Fatalf("provider = %v, %v", provider, err)
	}

	for name, source := range map[string]func(context.Context) (any, error){
		"missing secret": func(context.Context) (any, error) { return components.Security{ClientID: strPtr("c")}, nil },
		"source error":   func(context.Context) (any, error) { return nil, errors.New("boom") },
		"nil pointer":    func(context.Context) (any, error) { return (*components.Security)(nil), nil },
	} {
		if _, err := New(WithSecuritySource(source)).Market.tokenProvider(ctx, connectOptions{}); !errors.Is(err, ErrAuthentication) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
