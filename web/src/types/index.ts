export type ParcelVisibility = 'public' | 'site' | 'private'
export type ParcelStatus = 'draft' | 'published' | 'archived'

export interface User { id: string; email: string; display_name: string; role: 'platform_admin' | 'user' }
export interface Parcel {
  id: string
  site_id: string
  title: string
  body: string
  type: string
  visibility: ParcelVisibility
  status: ParcelStatus
  priority: number
  tags: string[]
  creator_id: string
  updated_at: string
}
export interface Page<T> { items: T[]; page: number; page_size: number }
