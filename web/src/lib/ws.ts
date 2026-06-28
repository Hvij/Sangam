import { useEffect, useRef, useState } from 'react';

// useChannel subscribes to a Sangam WebSocket channel like "backfill:<runId>" or
// "run-logs:<runId>". Returns the latest payloads received in order; the buffer
// is capped at 500 messages.
export function useChannel<T = unknown>(channel: string, enabled = true) {
  const [messages, setMessages] = useState<T[]>([]);
  const ref = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (!enabled || !channel) return;
    const idx = channel.indexOf(':');
    if (idx < 0) return;
    const kind = channel.slice(0, idx);
    const id = channel.slice(idx + 1);
    const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
    const url = `${proto}://${window.location.host}/api/v1/ws/${encodeURIComponent(kind)}/${encodeURIComponent(id)}`;
    const ws = new WebSocket(url);
    ref.current = ws;
    ws.onmessage = (e) => {
      try {
        const parsed = JSON.parse(e.data);
        setMessages((m) => (m.length >= 500 ? [...m.slice(1), parsed] : [...m, parsed]));
      } catch {
        // ignore
      }
    };
    return () => {
      ws.close();
      ref.current = null;
    };
  }, [channel, enabled]);

  return messages;
}
