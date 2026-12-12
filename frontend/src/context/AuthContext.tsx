import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import Box from '@mui/material/Box'
import CircularProgress from '@mui/material/CircularProgress'
import { authApi } from '../services/api'
import { refreshSession, setAccessToken, setSessionListener, withAuthLock } from '../services/client'
import type { User } from '../types/api'
import { useNotify } from './NotifyContext'

interface AuthState {
  user: User | null
  sessionExpired: boolean
  login: (email: string, password: string) => Promise<User>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [sessionExpired, setSessionExpired] = useState(false)
  const [restoring, setRestoring] = useState(true)
  const signedIn = useRef(false)
  const notify = useNotify()

  const apply = useCallback((next: User | null) => {
    signedIn.current = next !== null
    setUser(next)
  }, [])

  useEffect(() => {
    setSessionListener((next) => {
      setSessionExpired(next === null && signedIn.current)
      apply(next)
    })
    // restore the session before routes redirect
    refreshSession()
      .catch(() => notify('Could not reach the server.', 'error'))
      .finally(() => setRestoring(false))
  }, [apply, notify])

  const login = useCallback(
    async (email: string, password: string) => {
      const response = await withAuthLock(() => authApi.login({ email, password }))
      setAccessToken(response.access_token)
      setSessionExpired(false)
      apply(response.user)
      return response.user
    },
    [apply],
  )

  const logout = useCallback(async () => {
    try {
      await withAuthLock(authApi.logout)
    } catch {
      notify('Could not log out. Please try again.', 'error')
      return
    }
    setAccessToken(null)
    setSessionExpired(false)
    apply(null)
  }, [apply, notify])

  const value = useMemo(() => ({ user, sessionExpired, login, logout }), [user, sessionExpired, login, logout])

  if (restoring) {
    return (
      <Box sx={{ minHeight: '100vh', display: 'grid', placeItems: 'center' }}>
        <CircularProgress aria-label="Restoring your session" />
      </Box>
    )
  }
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const value = useContext(AuthContext)
  if (!value) throw new Error('useAuth must be used inside AuthProvider')
  return value
}
