import { useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'

import { apiRequest, setCsrfToken } from '../api/client'
import type { AuthResponse, Meta, User } from '../api/types'
import { AuthContext } from './context'

/** Reads the non-secret hint cookie the server sets on login. */
function hasSessionHint(): boolean {
  return document.cookie.split(';').some((part) => part.trim() === 'teamboard_signed_in=1')
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [meta, setMeta] = useState<Meta | null>(null)
  const [loading, setLoading] = useState(true)

  const applyAuth = useCallback((response: AuthResponse) => {
    setCsrfToken(response.csrf_token)
    setUser(response.user)
  }, [])

  const refresh = useCallback(async () => {
    try {
      applyAuth(await apiRequest<AuthResponse>('/auth/me'))
    } catch {
      setCsrfToken(null)
      setUser(null)
    }
  }, [applyAuth])

  useEffect(() => {
    let cancelled = false
    const bootstrap = async () => {
      try {
        const loaded = await apiRequest<Meta>('/meta')
        if (!cancelled) setMeta(loaded)
      } catch {
        // Meta is cosmetic; the app still works without it.
      }
      // Only ask who we are when the browser carries the sign-in hint cookie.
      // Without it the login page never fires /auth/me, so a signed-out visit
      // produces no 401 in the console.
      if (hasSessionHint()) {
        await refresh()
      } else {
        setCsrfToken(null)
        setUser(null)
      }
      if (!cancelled) setLoading(false)
    }
    void bootstrap()
    return () => {
      cancelled = true
    }
  }, [refresh])

  useEffect(() => {
    if (meta) document.title = meta.app_name
  }, [meta])

  const login = useCallback(
    async (username: string, password: string) => {
      const response = await apiRequest<AuthResponse>('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ username, password }),
      })
      applyAuth(response)
      return response.user
    },
    [applyAuth],
  )

  const logout = useCallback(async () => {
    try {
      await apiRequest<void>('/auth/logout', { method: 'POST' })
    } finally {
      setCsrfToken(null)
      setUser(null)
    }
  }, [])

  const changePassword = useCallback(
    async (currentPassword: string, newPassword: string) => {
      await apiRequest<void>('/auth/change-password', {
        method: 'POST',
        body: JSON.stringify({ current_password: currentPassword, new_password: newPassword }),
      })
      await refresh()
    },
    [refresh],
  )

  const value = useMemo(
    () => ({ user, meta, loading, login, logout, changePassword, refresh }),
    [user, meta, loading, login, logout, changePassword, refresh],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
