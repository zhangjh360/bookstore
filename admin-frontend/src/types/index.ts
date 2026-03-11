export type UserRole = 'super_admin' | 'admin' | 'user'

export interface User {
  id: number
  username: string
  email: string
  role: UserRole
  avatar?: string
  phone?: string
  created_at?: string
}

export interface Pagination {
  page: number
  page_size: number
  total: number
  total_page: number
}

export interface Book {
  id: number
  title: string
  author: string
  isbn: string
  publisher?: string
  publish_date?: string
  pages?: number
  price: number
  stock: number
  description?: string
  cover?: string
  category_id?: number
  categories?: Category[]
  created_at?: string
}

export interface Category {
  id: number
  name: string
  slug: string
  parent_id?: number | null
  sort?: number
  children?: Category[]
}

export interface OrderItem {
  id: number
  book_id: number
  book_title: string
  book_author?: string
  book_cover?: string
  price: number
  quantity: number
  subtotal?: number
}

export type OrderStatus = 'pending' | 'paid' | 'shipped' | 'completed' | 'cancelled'

export interface Order {
  id: number
  order_no: string
  status: OrderStatus
  total_amount: number
  payment_method?: string
  payment_time?: string
  shipment_time?: string
  receiver_name?: string
  receiver_phone?: string
  address?: string
  remark?: string
  items?: OrderItem[]
  order_items?: OrderItem[]
  created_at: string
}

export interface AuditLog {
  id: number
  user_id: number
  username: string
  action: string
  resource: string
  resource_id: number
  details: string
  ip_address: string
  created_at: string
}

export interface ApiEnvelope<T> {
  code: number
  message: string
  data: T
}

export interface PaginatedEnvelope<T> extends ApiEnvelope<T> {
  pagination: Pagination
}

export interface AuthPayload {
  token: string
  user: User
}
