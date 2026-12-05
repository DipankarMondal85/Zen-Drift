// ZenDrift — privacy-respecting usage counts.
//
// What it sends, in one small JSON body: how many times each feature was used,
// how long the sitting lasted, how long the first frame took, whether the load
// or the network failed, and a coarse device class. Nothing else.
//
// No cookie, no identifier, no user id, no IP stored, no cross-site anything.
// The server folds the numbers into one daily aggregate row per metric; there
// is no per-player table to look anything up in. See SECURITY.md.

const FLUSH_EVERY_MS = 60 * 1000;
const MAX_FEATURE_KEYS = 24;

export function deviceClass() {
  const w = Math.min(window.innerWidth || 0, window.screen?.width || 0);
  const touch = 'ontouchstart' in window || (navigator.maxTouchPoints || 0) > 0;
  if (w && w <= 560) return touch ? 'phone' : 'narrow';
  if (w && w <= 900) return touch ? 'tablet' : 'laptop';
  return 'desktop';
}

export function createTelemetry(options = {}) {
  const { endpoint = '/api/telemetry', version = '' } = options;
  const started = performance.now();
  const features = Object.create(null);
  let firstFrameMs = 0;
  let loadFailures = 0;
  let networkErrors = 0;
  let sent = false;

  function bump(name, amount = 1) {
    if (!name) return;
    const key = String(name).slice(0, 32);
    if (!(key in features) && Object.keys(features).length >= MAX_FEATURE_KEYS) return;
    features[key] = Math.min(100000, (features[key] || 0) + Math.max(1, Math.round(amount)));
  }

  function payload() {
    const sessionSeconds = Math.round((performance.now() - started) / 1000);
    return {
      features: { ...features },
      sessionSeconds: Math.max(0, Math.min(86400, sessionSeconds)),
      ttffMs: Math.max(0, Math.min(120000, Math.round(firstFrameMs))),
      loadFailures: Math.min(1000, loadFailures),
      networkErrors: Math.min(1000, networkErrors),
      deviceClass: deviceClass(),
      version,
    };
  }

  function send() {
    if (sent) return;
    const body = JSON.stringify(payload());
    sent = true;
    try {
      if (navigator.sendBeacon) {
        const blob = new Blob([body], { type: 'application/json' });
        if (navigator.sendBeacon(endpoint, blob)) return;
      }
    } catch {
      /* fall through to fetch */
    }
    try {
      fetch(endpoint, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body,
        keepalive: true,
      }).catch(() => {});
    } catch {
      /* nothing to do: a failed count is not a failed game */
    }
  }

  return {
    /** A feature was used once (or `amount` times). */
    feature: bump,
    /** The first frame is on screen. */
    firstFrame(ms) {
      firstFrameMs = ms || performance.now();
      bump('session_start');
    },
    /** A load failure: a script that did not arrive, a boot that threw. */
    loadFailure() {
      loadFailures += 1;
    },
    /** A network error: a request that never reached the server. */
    networkError() {
      networkErrors += 1;
    },
    payload,
    flush: send,
    start() {
      setInterval(send, FLUSH_EVERY_MS);
      window.addEventListener('pagehide', send);
      document.addEventListener('visibilitychange', () => {
        if (document.hidden) send();
      });
    },
  };
}
