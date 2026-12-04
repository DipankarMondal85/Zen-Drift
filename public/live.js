// Zen Drift — the realtime channel to the Go gateway.
//
// One WebSocket per player, opened at boot and kept alive for the session.
// Finishing a run posts the score over that socket instead of a fresh HTTPS
// request, and the gateway pushes the new Hall of Legends to every connected
// client, so the list updates without a reload.
//
// Everything degrades: if the socket cannot connect (or drops), the game keeps
// working and score submission falls back to the REST endpoint.

const PING_EVERY = 15000;
const SEND_TIMEOUT = 2500;

export function createLive(options = {}) {
  const {
    url,
    onLeaderboard = () => {},
    onStatus = () => {},
    onLatency = () => {},
    onError = () => {},
  } = options;

  let socket = null;
  let attempts = 0;
  let failures = 0;
  let stopped = false;
  let inflight = null;
  let pingTimer = null;
  let reconnectTimer = null;

  function setStatus(state) {
    onStatus(state);
  }

  function settle(ok, value) {
    if (!inflight) return;
    const { resolve, reject, timer } = inflight;
    inflight = null;
    clearTimeout(timer);
    if (ok) resolve(value);
    else reject(value instanceof Error ? value : new Error(String(value)));
  }

  function handle(raw) {
    let message;
    try {
      message = JSON.parse(raw);
    } catch {
      return;
    }
    switch (message.type) {
      case 'leaderboard':
        onLeaderboard(Array.isArray(message.rows) ? message.rows : []);
        break;
      case 'saved':
        settle(true, message.id);
        break;
      case 'error':
        onError(message.error || 'Realtime error');
        settle(false, new Error(message.error || 'Realtime error'));
        break;
      case 'pong':
        onLatency(Math.max(0, Date.now() - Number(message.t || 0)));
        break;
      default:
        break;
    }
  }

  function scheduleReconnect() {
    if (stopped) return;
    attempts += 1;
    const backoff = Math.min(15000, 500 * 2 ** Math.min(attempts, 5));
    reconnectTimer = setTimeout(open, backoff + Math.random() * 300);
  }

  function open() {
    if (stopped || !url) {
      setStatus('off');
      return;
    }
    try {
      socket = new WebSocket(url);
    } catch {
      setStatus('off');
      scheduleReconnect();
      return;
    }

    socket.addEventListener('open', () => {
      attempts = 0;
      failures = 0;
      setStatus('live');
      try {
        socket.send(JSON.stringify({ type: 'hello' }));
      } catch {
        /* the close handler will deal with it */
      }
      clearInterval(pingTimer);
      pingTimer = setInterval(() => {
        if (socket && socket.readyState === WebSocket.OPEN) {
          socket.send(JSON.stringify({ type: 'ping', t: Date.now() }));
        }
      }, PING_EVERY);
    });

    socket.addEventListener('message', (event) => handle(event.data));

    socket.addEventListener('close', () => {
      socket = null;
      clearInterval(pingTimer);
      setStatus('off');
      settle(false, new Error('Realtime connection closed'));
      failures += 1;
      if (failures >= 3) {
        // This host has no socket: fall back to REST and stay quiet.
        stopped = true;
        return;
      }
      scheduleReconnect();
    });

    socket.addEventListener('error', () => {
      // A close event always follows; nothing to do here.
    });
  }

  return {
    connect() {
      stopped = false;
      open();
    },
    stop() {
      stopped = true;
      clearTimeout(reconnectTimer);
      clearInterval(pingTimer);
      if (socket) socket.close();
    },
    isLive() {
      return !!socket && socket.readyState === WebSocket.OPEN;
    },
    /**
     * Submit a finished run over the socket. Resolves with the new row id, or
     * rejects so the caller can fall back to the REST endpoint.
     */
    sendScore(payload) {
      return new Promise((resolve, reject) => {
        if (!socket || socket.readyState !== WebSocket.OPEN) {
          reject(new Error('not connected'));
          return;
        }
        settle(false, new Error('superseded'));
        const timer = setTimeout(() => {
          inflight = null;
          reject(new Error('timeout'));
        }, SEND_TIMEOUT);
        inflight = { resolve, reject, timer };
        try {
          socket.send(JSON.stringify({ type: 'score', ...payload }));
        } catch (err) {
          settle(false, err);
        }
      });
    },
  };
}
