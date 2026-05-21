package ws

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"nhooyr.io/websocket"
)

// Handler builds a chi.HandlerFunc that upgrades the connection and pumps messages
// from the named channel for the duration of the connection. Auth is enforced by
// the chi auth middleware before this handler runs.
//
// The channel name on the URL is constructed as "<kind>:<resource_id>", letting the
// caller route by channel kind without per-resource handlers.
func (h *Hub) Handler(kindParam, idParam string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind := chi.URLParam(r, kindParam)
		id := chi.URLParam(r, idParam)
		if kind == "" || id == "" {
			http.Error(w, "missing channel parameters", http.StatusBadRequest)
			return
		}
		channel := kind + ":" + id

		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"*"},
		})
		if err != nil {
			return
		}
		defer c.Close(websocket.StatusInternalError, "internal error")

		sub := h.Subscribe(channel)
		defer h.Unsubscribe(channel, sub)

		ctx := r.Context()
		// Reader pump: discard inbound messages but detect disconnects.
		go func() {
			for {
				if _, _, err := c.Read(ctx); err != nil {
					return
				}
			}
		}()

		// Ping pump.
		ping := time.NewTicker(30 * time.Second)
		defer ping.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ping.C:
				pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
				if err := c.Ping(pctx); err != nil {
					cancel()
					return
				}
				cancel()
			case msg, ok := <-sub.C:
				if !ok {
					return
				}
				wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
				if err := c.Write(wctx, websocket.MessageText, msg); err != nil {
					cancel()
					return
				}
				cancel()
			}
		}
	}
}
