import axios, { type InternalAxiosRequestConfig } from 'axios'
import type { TokenResponse, User } from '../types/api'

export const http = axios.create({
  baseURL: import.meta.env.VITE_API_URL ?? 'http://localhost:8000/api/v1',
  timeout: 10_000,
  withCredentials: true,
})

// The access token is kept in memory only; the refresh cookie restores it.
let accessToken: string | null = null
let onSessionChange: (user: User | null) => void = () => {}

export function setAccessToken(token: string | null) {
  accessToken = token
}

export function setSessionListener(listener: (user: User | null) => void) {
  onSessionChange = listener
}

export function withAuthLock<T>(task: () => Promise<T>): Promise<T> {
  return navigator.locks ? (navigator.locks.request('foodalert-auth', task) as Promise<T>) : task()
}

let refreshing: Promise<User | null> | null = null

export function refreshSession(): Promise<User | null> {
  refreshing ??= withAuthLock(async () => {
    try {
      const { data } = await http.post<TokenResponse>('/auth/refresh')
      accessToken = data.access_token
      onSessionChange(data.user)
      return data.user
    } catch (error) {
      if (!axios.isAxiosError(error) || error.response?.status !== 401) throw error
      accessToken = null
      onSessionChange(null)
      return null
    }
  }).finally(() => {
    refreshing = null
  })
  return refreshing
}

http.interceptors.request.use((config) => {
  if (accessToken) config.headers.Authorization = `Bearer ${accessToken}`
  return config
})

http.interceptors.response.use(undefined, async (error) => {
  const config = axios.isAxiosError(error)
    ? (error.config as (InternalAxiosRequestConfig & { retried?: boolean }) | undefined)
    : undefined
  const expired =
    accessToken && config && !config.retried && error.response?.status === 401 && !config.url?.startsWith('/auth/')

  if (expired && (await refreshSession())) {
    config.retried = true
    return http(config)
  }
  return Promise.reject(error)
})

export function errorCode(error: unknown): string | undefined {
  return axios.isAxiosError(error) ? error.response?.data?.error?.code : undefined
}

export function errorMessage(error: unknown): string {
  if (axios.isAxiosError(error)) {
    return error.response?.data?.error?.message ?? 'Could not reach the server. Please try again.'
  }
  return 'Something went wrong.'
}
