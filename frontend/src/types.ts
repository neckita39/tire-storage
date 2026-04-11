export interface Order {
  id: number
  client_name: string
  client_phone: string
  client_address: string
  car_plate: string
  tire_name: string
  tire_condition: string
  quantity: number
  with_rims: boolean
  seasonality: '' | 'winter' | 'summer' | 'allseason'
  received_date: string
  storage_until: string | null
  price: number | null
  status: 'stored' | 'returned'
  returned_date: string | null
  consent_given: boolean
  notes: string
  created_by: number
  created_at: string
  updated_at: string
}

export interface OrdersResponse {
  orders: Order[]
  total: number
  stored: number
  returned: number
}

export interface User {
  id: number
  username: string
  role: 'super_admin' | 'admin'
  is_active: boolean
  created_at: string
}

export interface AuditEntry {
  id: number
  user_id: number | null
  username: string
  action: string
  entity_type: string
  entity_id: number | null
  details: string
  ip_address: string
  created_at: string
}

export interface Settings {
  company_name: string
  company_inn: string
  company_address: string
  company_phone: string
  company_email: string
}

export interface ApiError {
  error: string
  fields?: Record<string, string>
}
