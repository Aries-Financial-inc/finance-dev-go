// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"errors"
	"fmt"
	"regexp"
)

// Sentinel errors identifying each WebSocket failure category. Every error
// returned by this package matches ErrWebSocket with errors.Is, and also the
// sentinel for its specific category.
var (
	// ErrWebSocket is the base error matched by every WebSocket SDK failure.
	ErrWebSocket = errors.New("websocket error")
	// ErrConfiguration reports invalid connection settings.
	ErrConfiguration = errors.New("websocket configuration error")
	// ErrConnection reports a failure to connect, or a lost connection.
	ErrConnection = errors.New("websocket connection error")
	// ErrConnectionState reports an operation attempted while the connection
	// is not READY. It also matches ErrConnection.
	ErrConnectionState = errors.New("websocket connection state error")
	// ErrReconnectExhausted reports that every reconnect attempt failed. It
	// also matches ErrConnection.
	ErrReconnectExhausted = errors.New("websocket reconnect attempts exhausted")
	// ErrAuthentication reports a missing, rejected or expired credential.
	ErrAuthentication = errors.New("websocket authentication error")
	// ErrRequest reports an error response to a correlated request. Use
	// errors.As with *RequestError for the status, code and request ID.
	ErrRequest = errors.New("websocket request error")
	// ErrProtocol reports a frame that is not valid protocol JSON.
	ErrProtocol = errors.New("websocket protocol error")
	// ErrInvalidArgument reports an invalid subscription or request argument,
	// detected before anything is sent.
	ErrInvalidArgument = errors.New("websocket invalid argument")
	// ErrBackpressure reports that the incoming event queue overflowed because
	// events were not drained fast enough.
	ErrBackpressure = errors.New("websocket backpressure error")
)

var (
	bearerPattern = regexp.MustCompile(`(?i)(authorization\s*:\s*bearer\s+)[^\s,}\]]+`)
	secretPattern = regexp.MustCompile(`(?i)(token|client[_-]?secret|authorization)(\s*[=:]\s*)([^\s,}\]]+)`)
)

// redact removes bearer tokens and secrets from a message before it is
// exposed through an error string.
func redact(message string) string {
	message = bearerPattern.ReplaceAllString(message, "${1}[REDACTED]")
	return secretPattern.ReplaceAllString(message, "${1}${2}[REDACTED]")
}

// Error is a categorised WebSocket failure. Match it with errors.Is against
// the package sentinels, for example errors.Is(err, websocket.ErrAuthentication).
type Error struct {
	kind    error
	message string
	cause   error
}

func newError(kind error, message string, cause error) *Error {
	return &Error{kind: kind, message: redact(message), cause: cause}
}

// Error returns the redacted error message.
func (e *Error) Error() string {
	return e.message
}

// Unwrap returns the underlying cause, if any.
func (e *Error) Unwrap() error {
	return e.cause
}

// Is reports whether the error belongs to target's category.
func (e *Error) Is(target error) bool {
	switch target {
	case ErrWebSocket, e.kind:
		return true
	case ErrConnection:
		return e.kind == ErrConnectionState || e.kind == ErrReconnectExhausted
	}
	return false
}

func configurationError(format string, args ...any) error {
	return newError(ErrConfiguration, fmt.Sprintf(format, args...), nil)
}

func invalidArgument(format string, args ...any) error {
	return newError(ErrInvalidArgument, fmt.Sprintf(format, args...), nil)
}

func connectionError(message string, cause error) error {
	return newError(ErrConnection, message, cause)
}

func authenticationError(message string, cause error) error {
	return newError(ErrAuthentication, message, cause)
}

func protocolError(message string, cause error) error {
	return newError(ErrProtocol, message, cause)
}

// RequestError is returned when the server answers a correlated request,
// subscription or ping with an error payload.
type RequestError struct {
	// Message is the server's error message, with secrets redacted.
	Message string
	// Status is the HTTP-style status code, or 0 when the server sent none.
	Status int
	// Code is the server's machine-readable error code, if any.
	Code string
	// RequestID is the ID of the request that failed.
	RequestID string
}

// Error returns the redacted error message.
func (e *RequestError) Error() string {
	return e.Message
}

// Is reports whether target is ErrRequest or ErrWebSocket.
func (e *RequestError) Is(target error) bool {
	return target == ErrRequest || target == ErrWebSocket
}
