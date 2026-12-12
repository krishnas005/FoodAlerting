import type { Role } from '../types/api'

export const homeFor = (role: Role) => (role === 'owner' ? '/owner/dashboard' : '/restaurants')

export function afterLogin(role: Role, from?: string) {
  const allowed = role === 'owner' ? ['/owner/'] : ['/restaurants', '/my-alerts']
  return from && allowed.some((prefix) => from.startsWith(prefix)) ? from : homeFor(role)
}
