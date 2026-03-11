export type UserRole = 'super_admin' | 'admin' | 'user'

export interface User {
  id: number
  username: string
  email: string
  role: UserRole
  phone?: string
  avatar?: string
}

export interface AuthPayload {
  token: string
  user: User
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
  cover?: string
  description?: string
  category_id?: number
  categories?: Category[]
}

export interface Category {
  id: number
  name: string
  slug: string
  parent_id?: number | null
  sort?: number
}

export interface CartItem {
  id: number
  book_id: number
  book_title: string
  price: number
  cover?: string
  quantity: number
  book?: Book
}

export interface Address {
  id: number
  name: string
  phone: string
  province: string
  city: string
  district: string
  detail: string
  is_default: boolean
}

export type OrderStatus = 'pending' | 'paid' | 'shipped' | 'completed' | 'cancelled'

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

export interface ApiEnvelope<T> {
  code: number
  message: string
  data: T
}

export interface PaginatedEnvelope<T> extends ApiEnvelope<T> {
  pagination: Pagination
}
