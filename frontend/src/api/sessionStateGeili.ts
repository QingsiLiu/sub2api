// A non-secret generation changes on explicit login, never on silent renewal.
// It lets a delayed request distinguish a fresh login from a refresh in another tab.
const GENERATION_KEY = 'auth_login_generation'

export function markLoginGeili(): void {
  localStorage.setItem(GENERATION_KEY, globalThis.crypto?.randomUUID?.() ?? String(Date.now()))
}

export function loginIdentityGeili(): string {
  let owner = ''
  try {
    owner = String(JSON.parse(localStorage.getItem('auth_user') || 'null')?.id ?? '')
  } catch {
    // Malformed saved profiles are cleared by the auth store on startup.
  }
  return owner + ':' + (localStorage.getItem(GENERATION_KEY) || '')
}

export function changedLoginGeili() {
  return { status: 401, code: 'AUTH_SESSION_CHANGED', message: 'Authentication session changed.' }
}

export function temporaryRefreshStatusGeili(status: number): boolean {
  return [0, 408, 425, 429].includes(status) || status >= 500
}

// Remember only a known local page, never a query, fragment, OAuth URL or a user-supplied path.
const returnPages = new Set([
  '/dashboard', '/keys', '/batch-image', '/usage', '/redeem', '/affiliate', '/available-channels',
  '/profile', '/subscriptions', '/purchase', '/orders', '/settings/mcp', '/model-plaza'
])

export function expireLoginGeili(networkChanged = false): void {
  for (const key of ['auth_token', 'refresh_token', 'auth_user', 'token_expires_at']) {
    localStorage.removeItem(key)
  }
  sessionStorage.setItem('auth_expired', networkChanged ? 'network' : '1')
  const path = window.location.pathname
  if (path === '/login') return
  window.location.href = returnPages.has(path) ? '/login?redirect=' + encodeURIComponent(path) : '/login'
}
