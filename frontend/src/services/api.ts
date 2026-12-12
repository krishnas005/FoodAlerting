import { http } from './client'
import type {
  Dashboard, DemandRow, MenuItem, MenuItemInput, Notification, Restaurant, RestaurantInput,
  Role, Subscription, TokenResponse, User,
} from '../types/api'

const data = <T>(request: Promise<{ data: T }>) => request.then((response) => response.data)

export const authApi = {
  register: (body: { name: string; email: string; password: string; role: Role }) =>
    data(http.post<User>('/auth/register', body)),
  login: (body: { email: string; password: string }) =>
    data(http.post<TokenResponse>('/auth/login', body)),
  logout: () => data(http.post<void>('/auth/logout')),
}

export const publicApi = {
  restaurants: (search: string) =>
    data(http.get<Restaurant[]>('/restaurants', { params: { search, limit: 100 } })),
  restaurant: (id: string) => data(http.get<Restaurant>(`/restaurants/${id}`)),
  menu: (id: string) => data(http.get<MenuItem[]>(`/restaurants/${id}/menu`)),
}

export const ownerApi = {
  restaurant: () => data(http.get<Restaurant>('/owner/restaurant')),
  createRestaurant: (body: RestaurantInput) => data(http.post<Restaurant>('/owner/restaurant', body)),
  updateRestaurant: (body: RestaurantInput) => data(http.patch<Restaurant>('/owner/restaurant', body)),
  menu: () => data(http.get<MenuItem[]>('/owner/menu')),
  createItem: (body: MenuItemInput & { is_available: boolean }) =>
    data(http.post<MenuItem>('/owner/menu', body)),
  updateItem: (id: string, body: MenuItemInput) => data(http.patch<MenuItem>(`/owner/menu/${id}`, body)),
  archiveItem: (id: string) => data(http.delete<void>(`/owner/menu/${id}`)),
  setAvailability: (id: string, available: boolean) =>
    data(http.patch<{ item: MenuItem; changed: boolean }>(`/owner/menu/${id}/availability`, { available })),
  dashboard: () => data(http.get<Dashboard>('/owner/dashboard')),
  demand: () => data(http.get<DemandRow[]>('/owner/demand')),
}

export const customerApi = {
  subscriptions: (status?: 'active' | 'history') =>
    data(http.get<Subscription[]>('/subscriptions', { params: { status } })),
  subscribe: (itemId: string) => data(http.post<Subscription>('/subscriptions', { item_id: itemId })),
  cancel: (id: string) => data(http.delete<void>(`/subscriptions/${id}`)),
  notifications: () => data(http.get<Notification[]>('/notifications')),
}
