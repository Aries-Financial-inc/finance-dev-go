// Hand-maintained WebSocket client; preserved by Speakeasy persistent edits.

package websocket

import (
	"encoding/json"
	"reflect"
	"slices"
)

// genericMessage is an outgoing message in JSON-equivalent form, as stored
// for replay: {"type": ..., "id": ..., "payload": ...}.
type genericMessage = map[string]any

// activeSet holds the active subscriptions of a connection in the order they
// were made, keyed by subscriptionKey, so they can be replayed after a
// reconnect.
type activeSet struct {
	order []string
	items map[string]genericMessage
}

func newActiveSet() *activeSet {
	return &activeSet{items: map[string]genericMessage{}}
}

// subscriptionKey identifies a subscription by its type and payload,
// ignoring its ID. encoding/json sorts map keys, so the key is canonical.
func subscriptionKey(message genericMessage) string {
	encoded, _ := json.Marshal(map[string]any{
		"type":    message["type"],
		"payload": message["payload"],
	})
	return string(encoded)
}

func (a *activeSet) has(key string) bool {
	_, ok := a.items[key]
	return ok
}

func (a *activeSet) put(key string, message genericMessage) {
	if !a.has(key) {
		a.order = append(a.order, key)
	}
	a.items[key] = message
}

func (a *activeSet) remove(key string) {
	if !a.has(key) {
		return
	}
	delete(a.items, key)
	a.order = slices.DeleteFunc(a.order, func(k string) bool { return k == key })
}

// messages returns the active subscriptions in order.
func (a *activeSet) messages() []genericMessage {
	out := make([]genericMessage, 0, len(a.order))
	for _, key := range a.order {
		out = append(out, a.items[key])
	}
	return out
}

func (a *activeSet) len() int { return len(a.order) }

// unsubscribeCategories maps each stream flag of an unsubscribe request to the
// subscription fields that select that stream.
var unsubscribeCategories = []struct {
	flag   string
	fields []string
}{
	{"quote", []string{"quoteFields"}},
	{"trade", []string{"tradeFields"}},
	{"level2", []string{"level2"}},
	{"timeAndSales", []string{"timeAndSales", "timeAndSalesFields"}},
	{"greeks", []string{"greeksFields"}},
}

var unsubscribeFieldLists = []string{"quoteFields", "tradeFields", "greeksFields"}

// applyUnsubscribe updates the active market or chart subscriptions for a
// full or field-level unsubscribe message.
func (a *activeSet) applyUnsubscribe(message genericMessage) {
	payload := message["payload"]
	requested, isList := payload.([]any)
	if !isList {
		requested = []any{payload}
	}
	for _, removal := range requested {
		a.applyRemoval(removal)
	}
}

func (a *activeSet) applyRemoval(removal any) {
	if symbol, ok := removal.(string); ok {
		removal = map[string]any{"symbol": symbol}
	}
	request, ok := removal.(map[string]any)
	if !ok {
		return
	}
	symbol := request["symbol"]
	if !truthy(symbol) {
		return
	}
	full := true
	for key := range request {
		if key != "symbol" && key != "type" {
			full = false
		}
	}

	for _, key := range slices.Clone(a.order) {
		subscription := a.items[key]
		body := subscription["payload"]
		items, bodyIsList := body.([]any)
		if !bodyIsList {
			items = []any{body}
		}
		kept := make([]any, 0, len(items))
		for _, original := range items {
			originalMap, ok := original.(map[string]any)
			if !ok || !reflect.DeepEqual(originalMap["symbol"], symbol) {
				kept = append(kept, original)
				continue
			}
			if full {
				continue
			}
			if current, keep := removeFields(originalMap, request); keep {
				kept = append(kept, current)
			}
		}

		a.remove(key)
		if len(kept) == 0 {
			continue
		}
		if bodyIsList {
			subscription["payload"] = kept
		} else {
			subscription["payload"] = kept[0]
		}
		a.put(subscriptionKey(subscription), subscription)
	}
}

// removeFields applies a field-level removal to one subscription item and
// reports whether anything is left to subscribe to.
func removeFields(original, request map[string]any) (map[string]any, bool) {
	current := make(map[string]any, len(original))
	for k, v := range original {
		current[k] = v
	}
	for _, category := range unsubscribeCategories {
		if truthy(request[category.flag]) {
			for _, field := range category.fields {
				delete(current, field)
			}
		}
	}
	for _, field := range unsubscribeFieldLists {
		removed := asList(request[field])
		existing, ok := current[field].([]any)
		if len(removed) == 0 || !ok {
			continue
		}
		remaining := slices.DeleteFunc(slices.Clone(existing), func(value any) bool {
			return slices.ContainsFunc(removed, func(r any) bool { return reflect.DeepEqual(r, value) })
		})
		if len(remaining) > 0 {
			current[field] = remaining
		} else {
			delete(current, field)
		}
	}
	_, hasSymbol := current["symbol"]
	_, hasType := current["type"]
	// Chart items carry a single data mode in "type" and have nothing left to
	// subscribe to once the symbol's other fields are gone.
	if len(current) <= 2 && hasSymbol && hasType {
		return nil, false
	}
	if len(current) == 1 && hasSymbol {
		return nil, false
	}
	return current, true
}

func asList(value any) []any {
	switch v := value.(type) {
	case []any:
		return v
	case string:
		if v != "" {
			return []any{v}
		}
	}
	return nil
}

// removeTopic removes the active account-stream subscriptions for topic whose
// params include every given param. With no params, every subscription to the
// topic is removed.
func (a *activeSet) removeTopic(topic string, params map[string]any) {
	for _, key := range slices.Clone(a.order) {
		payload, _ := a.items[key]["payload"].(map[string]any)
		if payload == nil || payload["topic"] != topic {
			continue
		}
		active, _ := payload["params"].(map[string]any)
		matches := true
		for name, value := range params {
			if !reflect.DeepEqual(active[name], value) {
				matches = false
				break
			}
		}
		if matches {
			a.remove(key)
		}
	}
}
