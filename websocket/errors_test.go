// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"errors"
	"strings"
	"testing"
)

func TestErrorsRedactSecrets(t *testing.T) {
	err := connectionError(`failed: Authorization: Bearer abc.def token=xyz client_secret: s3cr3t, other`, nil)
	for _, secret := range []string{"abc.def", "xyz", "s3cr3t"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error leaks %q: %s", secret, err)
		}
	}
	if !strings.Contains(err.Error(), "other") {
		t.Fatalf("redaction removed too much: %s", err)
	}
}

func TestErrorCategories(t *testing.T) {
	cause := errors.New("cause")
	cases := []struct {
		err     error
		matches []error
		not     []error
	}{
		{newError(ErrConnectionState, "x", nil), []error{ErrWebSocket, ErrConnection, ErrConnectionState}, []error{ErrAuthentication}},
		{newError(ErrReconnectExhausted, "x", cause), []error{ErrWebSocket, ErrConnection, ErrReconnectExhausted, cause}, []error{ErrConnectionState}},
		{authenticationError("x", nil), []error{ErrWebSocket, ErrAuthentication}, []error{ErrConnection}},
		{protocolError("x", nil), []error{ErrWebSocket, ErrProtocol}, []error{ErrConnection}},
		{&RequestError{Message: "x", Status: 404}, []error{ErrWebSocket, ErrRequest}, []error{ErrConnection}},
	}
	for _, tc := range cases {
		for _, target := range tc.matches {
			if !errors.Is(tc.err, target) {
				t.Errorf("%v should match %v", tc.err, target)
			}
		}
		for _, target := range tc.not {
			if errors.Is(tc.err, target) {
				t.Errorf("%v should not match %v", tc.err, target)
			}
		}
	}
}
