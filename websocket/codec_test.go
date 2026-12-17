// Hand-maintained WebSocket tests; preserved by Speakeasy persistent edits.

package websocket

import (
	"errors"
	"strings"
	"testing"
)

func TestDecodeFrameHandlesNDJSONBlankLinesAndUnknownTypes(t *testing.T) {
	messages, err := decodeFrame([]byte("{\"type\":\"event\",\"payload\":{\"n\":1}}\n\n  \r\n{\"type\":\"future\",\"x\":2}"))
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}
	if messages[0].Type != TypeEvent || string(messages[0].Payload) != `{"n":1}` || !messages[0].Known() {
		t.Errorf("first message = %+v", messages[0])
	}
	if messages[1].Known() || messages[1].Type != "future" || string(messages[1].Raw) != `{"type":"future","x":2}` {
		t.Errorf("unknown message = %+v", messages[1])
	}
}

func TestDecodeFrameRejectsInvalidFrames(t *testing.T) {
	cases := map[string]string{
		"truncated JSON":       "{",
		"array":                "[]",
		"invalid UTF-8":        "\xff",
		"request without id":   `{"type":"request","payload":{}}`,
		"event payload array":  `{"type":"event","payload":[1]}`,
		"numeric id":           `{"type":"response","id":7}`,
		"subscribe no payload": `{"type":"subscribe","id":"a"}`,
		"bad second line":      "{\"type\":\"pong\"}\n{",
	}
	for name, frame := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := decodeFrame([]byte(frame))
			if !errors.Is(err, ErrProtocol) || !errors.Is(err, ErrWebSocket) {
				t.Fatalf("err = %v, want ErrProtocol", err)
			}
		})
	}
}

func TestDecodeFrameReportsLineNumbers(t *testing.T) {
	_, err := decodeFrame([]byte("{\"type\":\"pong\"}\n\n{"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("err = %v, want a line 3 error", err)
	}
}

func TestDecodeFrameAcceptsPayloadIDAndNullID(t *testing.T) {
	messages, err := decodeFrame([]byte(`{"type":"event","id":null,"payload":{"action":"authSuccess","id":"auth-1"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if messages[0].ID != "" || messages[0].Action() != "authSuccess" {
		t.Fatalf("message = %+v", messages[0])
	}
	if parsePayloadMeta(messages[0].Payload).id != "auth-1" {
		t.Fatal("payload id not parsed")
	}
}

func TestEncodeMessageIsCompactWithoutHTMLEscaping(t *testing.T) {
	encoded, err := encodeMessage(map[string]any{"a": 1, "b": "<&>"})
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `{"a":1,"b":"<&>"}` {
		t.Fatalf("encoded = %s", encoded)
	}
}

func TestPayloadMetaDetectsFailures(t *testing.T) {
	cases := []struct {
		payload string
		failed  bool
		message string
	}{
		{`{"status":200}`, false, "request failed"},
		{`{"status":404,"message":"not found"}`, true, "not found"},
		{`{"error":"denied"}`, true, "denied"},
		{`{"error":""}`, false, "request failed"},
		{`{"error":{"code":"x"}}`, true, `{"code":"x"}`},
		{`[1,2]`, false, "request failed"},
	}
	for _, tc := range cases {
		meta := parsePayloadMeta([]byte(tc.payload))
		if meta.failed() != tc.failed || meta.failureMessage() != tc.message {
			t.Errorf("%s: failed=%v message=%q", tc.payload, meta.failed(), meta.failureMessage())
		}
	}
}
