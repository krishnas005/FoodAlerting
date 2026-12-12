import type { MenuItem } from '../types/api'

export function matchesSearch(item: MenuItem, search: string) {
  const text = `${item.name} ${item.category} ${item.description}`.toLowerCase()
  return search.toLowerCase().split(/\s+/).every((word) => text.includes(word))
}
