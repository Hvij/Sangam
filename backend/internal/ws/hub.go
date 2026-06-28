// Package ws provides a lightweight pub/sub hub for streaming events to WebSocket
// subscribers (workflow run logs, MV backfill progress, MV health updates).
package ws

import (
	"sync"
)

// Hub fans out per-channel messages to all active subscribers.
type Hub struct {
	mu   sync.RWMutex
	subs map[string]map[*Subscriber]struct{}
}

// Subscriber receives messages on a channel.
type Subscriber struct {
	C chan []byte
}

// NewHub creates an empty hub.
func NewHub() *Hub {
	return &Hub{subs: make(map[string]map[*Subscriber]struct{})}
}

// Subscribe registers a subscriber on the given channel and returns it.
// The returned channel is buffered; slow consumers drop messages.
func (h *Hub) Subscribe(channel string) *Subscriber {
	s := &Subscriber{C: make(chan []byte, 64)}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[channel] == nil {
		h.subs[channel] = make(map[*Subscriber]struct{})
	}
	h.subs[channel][s] = struct{}{}
	return s
}

// Unsubscribe removes a subscriber.
func (h *Hub) Unsubscribe(channel string, s *Subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.subs[channel]; ok {
		delete(set, s)
		if len(set) == 0 {
			delete(h.subs, channel)
		}
	}
	close(s.C)
}

// Publish sends payload to every subscriber on the channel. Drops messages for
// subscribers whose buffers are full to avoid head-of-line blocking.
func (h *Hub) Publish(channel string, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for s := range h.subs[channel] {
		select {
		case s.C <- payload:
		default:
		}
	}
}
