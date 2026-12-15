import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { expireLoginGeili, markLoginGeili } from '../sessionStateGeili'

const post = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', () => ({ apiClient: { post } }))

describe('Geili sign-out and sign-in recovery', () => {
  beforeEach(() => {
    post.mockReset()
    localStorage.clear()
    sessionStorage.clear()
    localStorage.setItem('auth_token', 'original')
    localStorage.setItem('auth_user', JSON.stringify({ id: 7 }))
    markLoginGeili()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    localStorage.clear()
    sessionStorage.clear()
  })

  it('requests cookie cleanup even without a refresh token and signs out locally on timeout', async () => {
    const { logout } = await import('../auth')
    post.mockRejectedValueOnce(new Error('timeout'))
    await logout()
    expect(post).toHaveBeenCalledWith('/auth/logout', {}, { timeout: 5000 })
    expect(localStorage.getItem('auth_token')).toBeNull()
    expect(localStorage.getItem('auth_user')).toBeNull()
  })

  it('ignores a delayed sign-out response after a new login by the same user', async () => {
    const { logout } = await import('../auth')
    localStorage.setItem('refresh_token', 'old-renewal')
    let finish!: () => void
    post.mockImplementationOnce(() => new Promise<void>(resolve => { finish = resolve }))
    const pending = logout()
    markLoginGeili()
    localStorage.setItem('auth_token', 'new-login')
    localStorage.setItem('refresh_token', 'new-renewal')
    finish()
    await pending
    expect(localStorage.getItem('auth_token')).toBe('new-login')
    expect(localStorage.getItem('refresh_token')).toBe('new-renewal')
  })

  it.each([
    ['/keys', '/login?redirect=%2Fkeys'],
    ['/usage', '/login?redirect=%2Fusage'],
    ['/auth/oauth/callback', '/login'],
    ['/unknown', '/login']
  ])('only remembers a known page on expiry at %s', (pathname, expected) => {
    const location = { pathname, search: '?page=4', hash: '#detail', href: '' }
    vi.stubGlobal('window', { location })
    expireLoginGeili(true)
    expect(location.href).toBe(expected)
    expect(sessionStorage.getItem('auth_expired')).toBe('network')
  })
})
