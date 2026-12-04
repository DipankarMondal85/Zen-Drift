// Emberfall — Telegram Mini App bridge.
//
// Everything here is optional: when the page runs in a normal browser (or the
// Telegram SDK failed to load) every call is a no-op and the game behaves
// exactly as it does on the web. Nothing throws if the SDK is missing or an
// older Telegram client lacks a method.

const sdk = typeof window !== 'undefined' ? window.Telegram?.WebApp : null;

const platform = sdk?.platform || 'unknown';
const available = !!(sdk && platform !== 'unknown');

const INK = '#070a11';

function safe(fn) {
  try {
    fn();
  } catch {
    /* older clients: ignore */
  }
}

function applyChrome() {
  if (!available) return;
  // Keep the game dark, and make Telegram's header/background match it.
  safe(() => sdk.setHeaderColor?.(INK));
  safe(() => sdk.setBackgroundColor?.(INK));
}

function applyInsets() {
  if (!available || typeof document === 'undefined') return;
  const inset = sdk.contentSafeAreaInset || sdk.safeAreaInset;
  if (!inset) return;
  const root = document.documentElement;
  root.style.setProperty('--tg-top', `${inset.top || 0}px`);
  root.style.setProperty('--tg-bottom', `${inset.bottom || 0}px`);
}

export const telegram = {
  available,
  platform,
  version: sdk?.version || null,

  /** The player's Telegram name, or null outside Telegram. */
  user() {
    const user = sdk?.initDataUnsafe?.user;
    if (!user) return null;
    return {
      name: (user.first_name || user.username || '').trim(),
      id: user.id,
      photo: user.photo_url || null,
    };
  },

  /**
   * Wire the app into the client: ready, expand, colours, insets, back button
   * and the viewport-change event. `onBack` fires when the player taps
   * Telegram's back arrow; `onResize` when the viewport changes size.
   */
  init({ onBack, onResize } = {}) {
    if (!available) return this;
    safe(() => sdk.ready());
    safe(() => sdk.expand());
    // Bot API 7.7+: stop a downward swipe from closing the mini app mid-fight.
    safe(() => sdk.disableVerticalSwipes?.());
    applyChrome();
    applyInsets();
    safe(() => sdk.onEvent?.('themeChanged', applyChrome));
    safe(() => sdk.onEvent?.('viewportChanged', () => {
      applyInsets();
      onResize?.();
    }));
    safe(() => sdk.BackButton?.onClick(() => onBack?.()));
    return this;
  },

  /** Show or hide Telegram's back arrow (visible while a run is in progress). */
  setBackVisible(visible) {
    if (!available) return;
    safe(() => (visible ? sdk.BackButton?.show() : sdk.BackButton?.hide()));
  },

  /**
   * Haptics: 'light' | 'medium' | 'heavy' | 'success' | 'error' | 'select'.
   * Silent on clients without HapticFeedback (desktop/web).
   */
  haptic(kind) {
    if (!available) return;
    const haptics = sdk.HapticFeedback;
    if (!haptics) return;
    safe(() => {
      switch (kind) {
        case 'light':
        case 'medium':
        case 'heavy':
          haptics.impactOccurred(kind);
          break;
        case 'success':
        case 'error':
        case 'warning':
          haptics.notificationOccurred(kind);
          break;
        case 'select':
          haptics.selectionChanged();
          break;
        default:
          break;
      }
    });
  },
};

export default telegram;
