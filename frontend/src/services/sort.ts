import type { MenuItem } from '../types/api'

type Compare = (a: MenuItem, b: MenuItem) => number

export const SORTS = {
  name: { label: 'Name', compare: () => 0 },
  price_low: { label: 'Price: low to high', compare: (a, b) => a.price_paise - b.price_paise },
  price_high: { label: 'Price: high to low', compare: (a, b) => b.price_paise - a.price_paise },
  available: { label: 'Available first', compare: (a, b) => Number(b.is_available) - Number(a.is_available) },
  out_of_stock: { label: 'Out of stock first', compare: (a, b) => Number(a.is_available) - Number(b.is_available) },
} satisfies Record<string, { label: string; compare: Compare }>

export type SortKey = keyof typeof SORTS

export const sortItems = (items: MenuItem[], key: SortKey) =>
  [...items].sort((a, b) => SORTS[key].compare(a, b) || a.name.localeCompare(b.name))
