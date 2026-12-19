export interface User {
  id: number
  username: string
  email?: string
  is_active?: boolean
  created_at?: string
}
export interface Comment {
  id: number
  user_id: number
  post_id?: number
  content: string
  created_at?: string
  user?: Partial<User>
}
export interface Post {
  id: number
  user_id: number
  title: string
  content: string
  tags: string[] | null
  created_at: string
  updated_at?: string
  version?: number
  user?: Partial<User>
  comments?: Comment[] | null
  comments_count?: number
}
export interface FeedQuery {
  limit: number
  offset: number
  sort: 'asc' | 'desc'
  search: string
  title: string
  content: string
  tags: string
  since: string
  until: string
}
export interface PostPayload { title: string; content: string; tags: string[] }
export interface RegistrationPayload { username: string; email: string; password: string }
export interface Session { user: User; token?: string; development?: boolean }
