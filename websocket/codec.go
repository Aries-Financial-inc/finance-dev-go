// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Message types defined by the protocol.
const (
	TypeRequest     = "request"
	TypeResponse    = "response"
	TypeEvent       = "event"
	TypeSubscribe   = "subscribe"
	TypeUnsubscribe = "unsubscribe"
	TypeSubscribed  = "subscribed"
	TypePing        = "ping"
	TypePong        = "pong"
)

// Message is one protocol message received from the server. Messages with a
// type this SDK does not know are still delivered, with Known reporting false
// and Raw holding the original object.
type Message struct {
	// Type is the protocol message type, such as "event" or "subscribed".
	Type string `json:"type"`
	// ID correlates a message with the request that caused it, when present.
	ID string `json:"id,omitempty"`
	// Payload is the message body, undecoded.
	Payload json.RawMessage `json:"payload,omitempty"`
	// Raw is the complete JSON object as received.
	Raw json.RawMessage `json:"-"`
}

// Known reports whether the message type is one defined by the protocol.
func (m Message) Known() bool {
	_, ok := messageRules[m.Type]
	return ok
}

// DecodePayload unmarshals the payload into v, for example into a
// *MarketEvent, *ChartEvent or *AccountEvent.
func (m Message) DecodePayload(v any) error {
	if len(m.Payload) == 0 {
		return protocolError("message has no payload", nil)
	}
	if err := json.Unmarshal(m.Payload, v); err != nil {
		return protocolError(fmt.Sprintf("cannot decode %s payload", m.Type), err)
	}
	return nil
}

// Action returns payload.action, such as "snapshot" or "update", or "" when
// the payload has none.
func (m Message) Action() string {
	return parsePayloadMeta(m.Payload).action
}

// messageRule describes the shape of a known message type.
type messageRule struct {
	idRequired      bool
	payloadRequired bool
	payloadObject   bool // payload, when present, must be a JSON object
}

var messageRules = map[string]messageRule{
	TypeRequest:     {idRequired: true, payloadRequired: true, payloadObject: true},
	TypeResponse:    {payloadObject: true},
	TypeEvent:       {payloadObject: true},
	TypeSubscribe:   {payloadRequired: true},
	TypeUnsubscribe: {payloadRequired: true},
	TypeSubscribed:  {payloadObject: true},
	TypePing:        {},
	TypePong:        {},
}

// decodeFrame splits a frame into newline-delimited JSON messages and decodes
// each one in order.
func decodeFrame(frame []byte) ([]Message, error) {
	if !utf8.Valid(frame) {
		return nil, protocolError("invalid UTF-8 websocket frame at line 1", nil)
	}
	var messages []Message
	for index, line := range strings.Split(string(frame), "\n") {
		lineNo := index + 1
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		message, err := decodeLine([]byte(line), lineNo)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, nil
}

func decodeLine(line []byte, lineNo int) (Message, error) {
	if !json.Valid(line) {
		return Message{}, protocolError(fmt.Sprintf("invalid JSON at line %d", lineNo), nil)
	}
	if line[0] != '{' {
		return Message{}, protocolError(fmt.Sprintf("JSON value must be an object at line %d", lineNo), nil)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(line, &fields); err != nil {
		return Message{}, protocolError(fmt.Sprintf("invalid JSON at line %d", lineNo), err)
	}
	message := Message{Raw: append(json.RawMessage(nil), line...)}
	if raw, ok := fields["type"]; ok {
		_ = json.Unmarshal(raw, &message.Type)
	}
	rule, known := messageRules[message.Type]
	if !known {
		return message, nil
	}
	invalid := protocolError(fmt.Sprintf("invalid %s message at line %d", message.Type, lineNo), nil)

	if raw, ok := fields["id"]; ok && !isJSONNull(raw) {
		if err := json.Unmarshal(raw, &message.ID); err != nil {
			return Message{}, invalid
		}
	} else if rule.idRequired {
		return Message{}, invalid
	}

	raw, ok := fields["payload"]
	switch {
	case !ok:
		if rule.payloadRequired {
			return Message{}, invalid
		}
	case rule.payloadObject && firstByte(raw) != '{':
		return Message{}, invalid
	default:
		message.Payload = raw
	}
	return message, nil
}

func isJSONNull(raw json.RawMessage) bool {
	return string(bytes.TrimSpace(raw)) == "null"
}

func firstByte(raw json.RawMessage) byte {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return 0
	}
	return raw[0]
}

// encodeMessage renders a message as compact JSON without HTML escaping.
func encodeMessage(v any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// payloadMeta holds the payload fields used to route and correlate messages.
type payloadMeta struct {
	id        string
	action    string
	status    int
	hasError  bool
	errorText string
	message   string
	code      string
}

func parsePayloadMeta(payload json.RawMessage) payloadMeta {
	var meta payloadMeta
	if firstByte(payload) != '{' {
		return meta
	}
	var fields map[string]any
	if json.Unmarshal(payload, &fields) != nil {
		return meta
	}
	meta.id, _ = fields["id"].(string)
	meta.action, _ = fields["action"].(string)
	if status, ok := fields["status"].(float64); ok {
		meta.status = int(status)
	}
	if value, ok := fields["error"]; ok && truthy(value) {
		meta.hasError = true
		meta.errorText = stringify(value)
	}
	if value, ok := fields["message"]; ok && value != nil {
		meta.message = stringify(value)
	}
	if value, ok := fields["code"]; ok && value != nil {
		meta.code = stringify(value)
	}
	return meta
}

// failed reports whether the payload describes an error response.
func (m payloadMeta) failed() bool {
	return m.hasError || m.status >= 400
}

// failureMessage picks the most descriptive error text in the payload.
func (m payloadMeta) failureMessage() string {
	switch {
	case m.message != "":
		return m.message
	case m.errorText != "":
		return m.errorText
	}
	return "request failed"
}

func truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case float64:
		return v != 0
	case []any:
		return len(v) > 0
	case map[string]any:
		return len(v) > 0
	}
	return true
}

func stringify(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprint(v)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(encoded)
}
