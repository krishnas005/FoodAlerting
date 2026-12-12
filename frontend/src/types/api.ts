export type Role = 'owner' | 'customer'
export type FoodType = 'veg' | 'non_veg'
export type SubscriptionStatus = 'active' | 'notified' | 'cancelled'
export type NotificationStatus = 'pending' | 'sending' | 'sent' | 'failed' | 'skipped'

export interface User {
  id: string
  name: string
  email: string
  role: Role
}

export interface TokenResponse {
  access_token: string
  token_type: string
  user: User
}

export interface Restaurant {
  id: string
  name: string
  description: string
  address: string
  cuisine: string
  image_url: string | null
  created_at: string
  updated_at: string
}

export interface RestaurantInput {
  name: string
  description: string
  address: string
  cuisine: string
  image_url: string | null
}

export interface MenuItem {
  id: string
  restaurant_id: string
  name: string
  description: string
  category: string
  food_type: FoodType
  price_paise: number
  image_url: string | null
  is_available: boolean
  version: number
  updated_at: string
}

export interface MenuItemInput {
  name: string
  description: string
  category: string
  food_type: FoodType
  price_paise: number
  image_url: string | null
}

export interface Dashboard {
  total_items: number
  available_items: number
  out_of_stock_items: number
  active_subscriptions: number
}

export interface DemandRow {
  item_id: string
  name: string
  category: string
  waiting_customers: number
}

export interface Subscription {
  id: string
  item_id: string
  item_name: string
  restaurant_id: string
  restaurant_name: string
  status: SubscriptionStatus
  created_at: string
  completed_at: string | null
  cancellation_reason: string | null
}

export interface Notification {
  id: string
  subscription_id: string
  item_name: string
  restaurant_name: string
  status: NotificationStatus
  created_at: string
  sent_at: string | null
}
