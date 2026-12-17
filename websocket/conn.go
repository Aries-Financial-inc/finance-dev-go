// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"iter"
	"math"
	mathrand "math/rand/v2"
	"net/http"
	"sync"
	"time"

	ws "github.com/coder/websocket"
)

// State is the lifecycle state of a connection.
type State string

// Connection states.
const (
	StateDisconnected   State = "DISCONNECTED"
	StateConnecting     State = "CONNECTING"
	StateAuthenticating State = "AUTHENTICATING"
	StateReady          State = "READY"
	StateReconnecting   State = "RECONNECTING"
	StateClosing        State = "CLOSING"
	StateClosed         State = "CLOSED"
	StateFailed         State = "FAILED"
)

// Payload actions that drive the authentication lifecycle.
const (
	actionAuthSuccess  = "authSuccess"
	actionAuthRequired = "authRequired"
	actionAuthTimeout  = "authTimeout"
	actionAuthExpired  = "authExpired"
	actionRefreshAuth  = "refreshAuth"
	actionError        = "error"
)

var (
	// errAuthTimedOut marks an authentication timeout, which is retried
	// during a reconnect but fails an initial Connect.
	errAuthTimedOut = errors.New("authentication timed out")
	// errSessionExpired marks a server-side token expiry (authExpired).
	errSessionExpired = errors.New("websocket session expired")
)

// Conn is an authenticated WebSocket connection with a single reader
// goroutine. Correlated responses are returned to the caller that sent the
// request; every other message is queued for Next or All.
//
// Transient disconnects are retried with exponential backoff and jitter. A
// reconnected session authenticates again and, when ReplaySubscriptions is
// set, replays the active subscriptions.
//
// Conn is safe for concurrent use. Use the typed MarketStream, ChartStream
// and AccountStream returned by the SDK resources rather than Conn directly.
type Conn struct {
	url        string
	provider   TokenProvider
	cfg        Config
	header     http.Header
	httpClient *http.Client

	mu               sync.Mutex
	state            State
	sess             *session
	pending          map[string]chan result
	authID           string
	active           *activeSet
	terminal         error
	terminalReported bool
	started          bool
	stopped          bool // Close was called or the connection failed
	closing          bool // Close was called

	events   chan Message
	done     chan struct{}
	doneOnce sync.Once
	lifetime context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

type result struct {
	msg Message
	err error
}

// session is one underlying socket. A reconnect replaces it.
type session struct {
	socket *ws.Conn
	ctx    context.Context // cancelled when the session ends
	cancel context.CancelFunc
	done   chan struct{} // closed when the reader exits
	err    error         // why the reader exited; read after done
}

// end stops the session's keepalive and closes its socket.
func (s *session) end() {
	s.cancel()
	_ = s.socket.CloseNow()
}

// ConnOption customises a Conn created by NewConn.
type ConnOption func(*Conn)

// WithHTTPHeader adds headers to the WebSocket handshake request.
func WithHTTPHeader(header http.Header) ConnOption {
	return func(c *Conn) { c.header = header.Clone() }
}

// WithHTTPClient sets the HTTP client used for the WebSocket handshake.
func WithHTTPClient(client *http.Client) ConnOption {
	return func(c *Conn) { c.httpClient = client }
}

// NewConn returns an unconnected connection to url. A nil cfg uses
// DefaultConfig. Call Connect before any other operation.
func NewConn(url string, provider TokenProvider, cfg *Config, opts ...ConnOption) (*Conn, error) {
	config := DefaultConfig()
	if cfg != nil {
		config = *cfg
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	if provider == nil {
		return nil, authenticationError("a token provider is required", nil)
	}
	lifetime, cancel := context.WithCancel(context.Background())
	c := &Conn{
		url:      url,
		provider: provider,
		cfg:      config,
		state:    StateDisconnected,
		pending:  map[string]chan result{},
		active:   newActiveSet(),
		events:   make(chan Message, config.IncomingQueueSize),
		done:     make(chan struct{}),
		lifetime: lifetime,
		cancel:   cancel,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// State returns the current connection state.
func (c *Conn) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

// Done is closed when the connection has stopped for good, after Close or a
// terminal failure. Queued events can still be read with Next.
func (c *Conn) Done() <-chan struct{} {
	return c.done
}

// Connect opens the socket and authenticates. It returns once the connection
// is READY. ctx bounds connecting and authenticating only; the connection
// then lives until Close. On failure the connection is closed and the error
// matches ErrConnection or ErrAuthentication.
func (c *Conn) Connect(ctx context.Context) error {
	c.mu.Lock()
	if c.started || c.stopped {
		c.mu.Unlock()
		return newError(ErrConnectionState, "Connect may only be called once, on a new connection", nil)
	}
	c.started = true
	c.state = StateConnecting
	c.mu.Unlock()

	err := c.establish(ctx, false)
	if err == nil {
		c.mu.Lock()
		if !c.stopped {
			c.wg.Add(1)
			go c.supervise()
		}
		c.mu.Unlock()
		return nil
	}
	_ = c.Close()
	switch {
	case errors.Is(err, ErrAuthentication), errors.Is(err, ErrConnection):
		return err
	case errors.Is(err, ErrRequest):
		return authenticationError("WebSocket authentication was rejected", err)
	}
	return connectionError("Unable to connect or authenticate websocket", err)
}

// establish dials a new session, authenticates it and, when recovering,
// replays the active subscriptions.
func (c *Conn) establish(ctx context.Context, recovering bool) error {
	dialCtx, cancel := context.WithTimeout(ctx, c.cfg.ConnectTimeout)
	socket, _, err := ws.Dial(dialCtx, c.url, &ws.DialOptions{
		HTTPClient: c.httpClient,
		HTTPHeader: c.header,
	})
	cancel()
	if err != nil {
		return connectionError("Unable to connect websocket", err)
	}
	socket.SetReadLimit(c.cfg.MaxMessageSize)

	sessCtx, sessCancel := context.WithCancel(c.lifetime)
	sess := &session{socket: socket, ctx: sessCtx, cancel: sessCancel, done: make(chan struct{})}

	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		sess.end()
		return connectionError("WebSocket connection was closed", nil)
	}
	c.sess = sess
	c.state = StateAuthenticating
	c.mu.Unlock()

	c.wg.Add(1)
	go c.readLoop(sess)

	if err := c.authenticate(ctx, sess); err != nil {
		sess.end()
		<-sess.done
		return err
	}

	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return connectionError("WebSocket connection was closed", nil)
	}
	c.state = StateReady
	var replay []genericMessage
	if recovering && c.cfg.ReplaySubscriptions {
		replay = c.active.messages()
	}
	c.mu.Unlock()

	for _, message := range replay {
		// A failed write ends the session; the supervisor then reconnects.
		if c.write(sess.ctx, sess, message) != nil {
			break
		}
	}
	c.wg.Add(1)
	go c.keepalive(sess)
	return nil
}

// authenticate sends the auth request on sess and waits for its answer.
func (c *Conn) authenticate(ctx context.Context, sess *session) error {
	token, err := c.provider.Token(ctx)
	if err != nil {
		if errors.Is(err, ErrAuthentication) {
			return err
		}
		return authenticationError("Unable to obtain websocket access token", err)
	}
	id := newID("auth")
	ch := c.addPending(id)
	c.mu.Lock()
	c.authID = id
	c.mu.Unlock()
	defer c.removePending(id)

	message := map[string]any{
		"type": TypeRequest,
		"id":   id,
		"payload": map[string]any{
			"method": http.MethodPost,
			"path":   "/auth",
			"body":   map[string]any{"token": token},
		},
	}
	if err := c.write(ctx, sess, message); err != nil {
		return connectionError("Unable to send websocket authentication", err)
	}

	timer := time.NewTimer(c.cfg.AuthTimeout)
	defer timer.Stop()
	select {
	case r := <-ch:
		if r.err != nil {
			return r.err
		}
		if r.msg.Action() != actionAuthSuccess {
			return authenticationError("WebSocket authentication was rejected", nil)
		}
		return nil
	case <-timer.C:
		return authenticationError("WebSocket authentication timed out", errAuthTimedOut)
	case <-sess.done:
		return connectionError("WebSocket connection closed during authentication", sess.err)
	case <-ctx.Done():
		return connectionError("WebSocket authentication was cancelled", ctx.Err())
	}
}

// readLoop is the only reader of sess. It exits on the first transport,
// protocol or dispatch error, which it leaves in sess.err.
func (c *Conn) readLoop(sess *session) {
	defer c.wg.Done()
	defer close(sess.done)
	for {
		_, frame, err := sess.socket.Read(sess.ctx)
		if err != nil {
			sess.err = err
			return
		}
		messages, err := decodeFrame(frame)
		if err != nil {
			sess.err = err
			return
		}
		for _, message := range messages {
			if err := c.dispatch(sess, message); err != nil {
				sess.err = err
				return
			}
		}
	}
}

// dispatch routes one incoming message: lifecycle actions are handled here,
// correlated responses go to their waiting caller and everything else is
// queued as an event.
func (c *Conn) dispatch(sess *session, message Message) error {
	if !message.Known() {
		return c.enqueue(message)
	}
	meta := parsePayloadMeta(message.Payload)
	id := message.ID
	if id == "" {
		id = meta.id
	}

	switch meta.action {
	case actionAuthExpired:
		return errSessionExpired
	case actionAuthRequired, actionAuthTimeout:
		text := meta.errorText
		if text == "" {
			text = meta.action
		}
		return authenticationError(text, nil)
	case actionRefreshAuth:
		c.wg.Add(1)
		go c.refreshAuth(sess)
		return nil
	}

	c.mu.Lock()
	authID := c.authID
	ch, ok := c.pending[id]
	correlated := ok && id != "" && (id == authID ||
		message.Type == TypeResponse || message.Type == TypeSubscribed || message.Type == TypePong ||
		meta.action == actionAuthSuccess || meta.action == actionError)
	if !correlated && meta.action == actionAuthSuccess {
		// The server may answer the auth request without echoing its ID.
		ch, correlated = c.pending[authID]
		id = authID
	}
	if correlated {
		delete(c.pending, id)
	}
	c.mu.Unlock()

	if !correlated {
		return c.enqueue(message)
	}
	switch {
	case id == authID && (meta.failed() || meta.action == actionError):
		ch <- result{err: authenticationError("WebSocket authentication was rejected", nil)}
	case meta.failed() || meta.action == actionError:
		ch <- result{err: &RequestError{
			Message:   redact(meta.failureMessage()),
			Status:    meta.status,
			Code:      meta.code,
			RequestID: id,
		}}
	default:
		ch <- result{msg: message}
	}
	return nil
}

func (c *Conn) enqueue(message Message) error {
	select {
	case c.events <- message:
		return nil
	default:
		return newError(ErrBackpressure, "Incoming websocket queue is full; drain events faster or increase IncomingQueueSize", nil)
	}
}

// supervise waits for each session to end and reconnects or fails.
func (c *Conn) supervise() {
	defer c.wg.Done()
	for {
		c.mu.Lock()
		sess := c.sess
		c.mu.Unlock()

		<-sess.done
		sess.end()
		if c.isStopped() {
			return
		}

		cause := sess.err
		if !c.reconnectable(cause) {
			c.fail(terminalError(cause))
			return
		}
		if err := c.reconnect(); err != nil {
			if !c.isStopped() {
				c.fail(err)
			}
			return
		}
	}
}

func (c *Conn) reconnectable(err error) bool {
	if !c.cfg.Reconnect {
		return false
	}
	for _, permanent := range []error{ErrProtocol, ErrAuthentication, ErrBackpressure, ErrRequest} {
		if errors.Is(err, permanent) {
			return false
		}
	}
	return true
}

// terminalError converts the reason a session ended into the error reported
// to the application when it is not reconnected.
func terminalError(cause error) error {
	switch {
	case errors.Is(cause, errSessionExpired):
		return authenticationError("WebSocket session expired", cause)
	case errors.Is(cause, ErrWebSocket):
		return cause
	}
	return connectionError("WebSocket connection lost", cause)
}

// reconnect replaces the lost session, retrying with exponential backoff.
func (c *Conn) reconnect() error {
	c.setState(StateReconnecting)
	var last error
	for attempt := 0; attempt < c.cfg.ReconnectMaxAttempts; attempt++ {
		select {
		case <-time.After(c.backoff(attempt)):
		case <-c.lifetime.Done():
			return connectionError("WebSocket connection was closed", nil)
		}
		err := c.establish(c.lifetime, true)
		if err == nil {
			return nil
		}
		if c.isStopped() {
			return err
		}
		if errors.Is(err, ErrAuthentication) && !errors.Is(err, errAuthTimedOut) {
			return err
		}
		last = err
		c.setState(StateReconnecting)
	}
	return newError(ErrReconnectExhausted, "WebSocket reconnect attempts exhausted", last)
}

// backoff returns the jittered delay before reconnect attempt n (from 0).
func (c *Conn) backoff(attempt int) time.Duration {
	delay := float64(c.cfg.ReconnectInitialDelay) * math.Pow(2, float64(attempt))
	delay = math.Min(delay, float64(c.cfg.ReconnectMaxDelay))
	jitter := c.cfg.ReconnectJitter
	return time.Duration(delay * (1 - jitter + 2*jitter*mathrand.Float64()))
}

// keepalive pings the server every PingInterval and drops the session when a
// pong does not arrive in time, which triggers a reconnect.
func (c *Conn) keepalive(sess *session) {
	defer c.wg.Done()
	ticker := time.NewTicker(c.cfg.PingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-sess.ctx.Done():
			return
		case <-ticker.C:
		}
		if c.State() != StateReady {
			continue
		}
		id := newID("ping")
		ch := c.addPending(id)
		err := c.write(sess.ctx, sess, map[string]any{"type": TypePing, "id": id})
		if err == nil {
			timer := time.NewTimer(c.cfg.PongTimeout)
			select {
			case r := <-ch:
				err = r.err
			case <-timer.C:
				err = errors.New("pong timeout")
			case <-sess.ctx.Done():
			}
			timer.Stop()
		}
		c.removePending(id)
		if sess.ctx.Err() != nil {
			return
		}
		if err != nil {
			_ = sess.socket.CloseNow()
			return
		}
	}
}

// refreshAuth answers a refreshAuth action by authenticating again with a
// fresh token. A rejected refresh fails the connection.
func (c *Conn) refreshAuth(sess *session) {
	defer c.wg.Done()
	err := c.authenticate(c.lifetime, sess)
	if err == nil || c.isStopped() {
		return
	}
	select {
	case <-sess.done:
		// The session dropped mid-refresh; the supervisor reconnects.
		return
	default:
	}
	c.fail(authenticationError("WebSocket token refresh was rejected", err))
}

// fail stops the connection with a terminal error, reported by Next after
// queued events are drained.
func (c *Conn) fail(err error) {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return
	}
	c.stopped = true
	c.terminal = err
	c.state = StateFailed
	pending := c.takePendingLocked()
	sess := c.sess
	c.mu.Unlock()

	for _, ch := range pending {
		ch <- result{err: connectionError("WebSocket connection failed", err)}
	}
	if sess != nil {
		sess.end()
	}
	c.cancel()
	c.doneOnce.Do(func() { close(c.done) })
}

// Close closes the socket and stops the reader and keepalive goroutines. It
// fails pending requests with ErrConnection and is safe to call more than
// once. Events queued before Close can still be read with Next.
func (c *Conn) Close() error {
	c.mu.Lock()
	if c.closing {
		c.mu.Unlock()
		return nil
	}
	c.closing = true
	c.stopped = true
	c.state = StateClosing
	pending := c.takePendingLocked()
	sess := c.sess
	c.mu.Unlock()

	for _, ch := range pending {
		ch <- result{err: connectionError("WebSocket connection was closed", nil)}
	}
	if sess != nil {
		closed := make(chan struct{})
		go func() {
			_ = sess.socket.Close(ws.StatusNormalClosure, "")
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(c.cfg.CloseTimeout):
			_ = sess.socket.CloseNow()
		}
		sess.cancel()
	}
	c.cancel()

	stopped := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(c.cfg.CloseTimeout):
	}

	c.setState(StateClosed)
	c.doneOnce.Do(func() { close(c.done) })
	return nil
}

// Next returns the next queued event, blocking until one arrives, ctx ends
// or the connection stops. After the queue drains on a stopped connection it
// returns the terminal error once, if the connection failed, and io.EOF from
// then on.
func (c *Conn) Next(ctx context.Context) (Message, error) {
	select {
	case message := <-c.events:
		return message, nil
	default:
	}
	select {
	case message := <-c.events:
		return message, nil
	case <-c.done:
		select {
		case message := <-c.events:
			return message, nil
		default:
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.terminal != nil && !c.terminalReported {
			c.terminalReported = true
			return Message{}, c.terminal
		}
		return Message{}, io.EOF
	case <-ctx.Done():
		return Message{}, ctx.Err()
	}
}

// All iterates over events until the connection stops or ctx ends. A
// terminal failure or ctx error is yielded as the last element; a clean
// Close ends the iteration without an error.
//
//	for message, err := range stream.All(ctx) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(message.Type, string(message.Payload))
//	}
func (c *Conn) All(ctx context.Context) iter.Seq2[Message, error] {
	return func(yield func(Message, error) bool) {
		for {
			message, err := c.Next(ctx)
			if errors.Is(err, io.EOF) {
				return
			}
			if !yield(message, err) || err != nil {
				return
			}
		}
	}
}

// Err returns the terminal error of a failed connection, or nil.
func (c *Conn) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.terminal
}

// RequestPayload is a request sent over the socket.
type RequestPayload struct {
	Method string         `json:"method"`
	Path   string         `json:"path"`
	Query  map[string]any `json:"query,omitempty"`
	Body   any            `json:"body,omitempty"`
}

// Request sends a request and waits for its correlated response. An error
// response is returned as a *RequestError.
func (c *Conn) Request(ctx context.Context, request RequestPayload) (Message, error) {
	return c.Exchange(ctx, TypeRequest, request)
}

// Exchange sends a message of the given type with a new ID and waits for the
// correlated response, for at most RequestTimeout. An error response is
// returned as a *RequestError.
func (c *Conn) Exchange(ctx context.Context, messageType string, payload any) (Message, error) {
	return c.exchange(ctx, messageType, payload, nil)
}

// exchange sends a message and waits for its response. When the response
// succeeds, onSuccess runs with the sent message in generic form.
func (c *Conn) exchange(ctx context.Context, messageType string, payload any, onSuccess func(genericMessage)) (Message, error) {
	sess, err := c.readySession()
	if err != nil {
		return Message{}, err
	}
	message, err := newGenericMessage(messageType, payload)
	if err != nil {
		return Message{}, err
	}
	id := message["id"].(string)
	ch := c.addPending(id)
	defer c.removePending(id)

	ctx, cancel := context.WithTimeout(ctx, c.cfg.RequestTimeout)
	defer cancel()
	if err := c.write(ctx, sess, message); err != nil {
		return Message{}, connectionError("Unable to send websocket message", err)
	}
	select {
	case r := <-ch:
		if r.err == nil && onSuccess != nil {
			c.mu.Lock()
			onSuccess(message)
			c.mu.Unlock()
		}
		return r.msg, r.err
	case <-ctx.Done():
		return Message{}, connectionError("WebSocket request "+id+" did not complete", ctx.Err())
	}
}

// Subscribe sends a subscribe message without waiting for an
// acknowledgement and records it for replay after a reconnect. A
// subscription identical to an active one is not sent again. It returns the
// message ID.
func (c *Conn) Subscribe(ctx context.Context, payload any) (string, error) {
	return c.send(ctx, TypeSubscribe, payload)
}

// Unsubscribe sends an unsubscribe message without waiting for an
// acknowledgement and removes the matching subscriptions from replay. It
// returns the message ID.
func (c *Conn) Unsubscribe(ctx context.Context, payload any) (string, error) {
	return c.send(ctx, TypeUnsubscribe, payload)
}

// send writes a subscribe or unsubscribe message and updates the active
// subscriptions.
func (c *Conn) send(ctx context.Context, messageType string, payload any) (string, error) {
	sess, err := c.readySession()
	if err != nil {
		return "", err
	}
	message, err := newGenericMessage(messageType, payload)
	if err != nil {
		return "", err
	}
	id := message["id"].(string)
	key := subscriptionKey(message)

	c.mu.Lock()
	if messageType == TypeSubscribe && c.active.has(key) {
		existing := c.active.items[key]["id"].(string)
		c.mu.Unlock()
		return existing, nil
	}
	c.mu.Unlock()

	writeCtx, cancel := context.WithTimeout(ctx, c.cfg.RequestTimeout)
	defer cancel()
	if err := c.write(writeCtx, sess, message); err != nil {
		return "", connectionError("Unable to send websocket message", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	switch messageType {
	case TypeSubscribe:
		c.active.put(key, message)
	case TypeUnsubscribe:
		c.active.applyUnsubscribe(message)
	}
	return id, nil
}

// readySession returns the current session, or an ErrConnectionState error
// when the connection is not READY.
func (c *Conn) readySession() (*session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != StateReady || c.sess == nil {
		return nil, newError(ErrConnectionState, "WebSocket must be authenticated and READY before this operation", nil)
	}
	return c.sess, nil
}

func (c *Conn) write(ctx context.Context, sess *session, message any) error {
	data, err := encodeMessage(message)
	if err != nil {
		return err
	}
	return sess.socket.Write(ctx, ws.MessageText, data)
}

func (c *Conn) addPending(id string) chan result {
	ch := make(chan result, 1)
	c.mu.Lock()
	c.pending[id] = ch
	c.mu.Unlock()
	return ch
}

func (c *Conn) removePending(id string) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

func (c *Conn) takePendingLocked() map[string]chan result {
	pending := c.pending
	c.pending = map[string]chan result{}
	return pending
}

func (c *Conn) setState(state State) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.stopped || state == StateClosed {
		c.state = state
	}
}

func (c *Conn) isStopped() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

// newGenericMessage builds an outgoing message with a new ID, in the generic
// form stored for replay.
func newGenericMessage(messageType string, payload any) (genericMessage, error) {
	generic, err := toGeneric(payload)
	if err != nil {
		return nil, invalidArgument("cannot encode %s payload: %v", messageType, err)
	}
	return genericMessage{"type": messageType, "id": newID(messageType), "payload": generic}, nil
}

// newID returns a unique message ID such as "subscribe-1f0c…".
func newID(prefix string) string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return prefix + "-" + hex.EncodeToString(b[:])
}
