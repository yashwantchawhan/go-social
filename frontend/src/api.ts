import type { User, Comment, Post, FeedQuery, PostPayload, RegistrationPayload, Session } from './types.ts'

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
    this.name = 'ApiError'
  }
}
export type RequestOptions = { method?: string; body?: unknown; token?: string; signal?: AbortSignal }
const env = import.meta.env ?? {}
const loginPath = env.VITE_LOGIN_PATH || '/v1/auth/login'
const mePath = env.VITE_ME_PATH || '/v1/users/me'

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, token, signal } = options
  const headers = new Headers({ Accept: 'application/json' })
  if (body !== undefined) headers.set('Content-Type', 'application/json')
  if (token) headers.set('Authorization', 'Bearer ' + token)
  let response: Response
  try {
    response = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body), signal, credentials: 'same-origin' })
  } catch (error) {
    if (error instanceof Error && error.name === 'AbortError') throw error
    throw new ApiError(0, 'Cannot reach the Go API. Check that the backend is running.')
  }
  if (response.status === 204) return undefined as T
  const raw = await response.text()
  let payload: any
  try { payload = raw ? JSON.parse(raw) : undefined }
  catch { payload = undefined }
  if (!response.ok) {
    const detail = payload?.error ?? payload?.message
    throw new ApiError(response.status,
      typeof detail === 'string' ? detail : response.status === 401 ? 'Invalid credentials or expired session.' :
      response.status === 409 ? 'Conflict. Refresh and try again.' : `Request failed (HTTP ${response.status}).`)
  }
  if (raw && payload === undefined) throw new ApiError(502, 'Unexpected response from the Go API. Check the API route.')
  return (payload && typeof payload === 'object' && 'data' in payload ? payload.data : payload) as T
}

export const feedDefaults: FeedQuery = {limit: 10, offset: 0, sort: 'desc', search: '', title: '', content: '', tags: '', since: '', until: ''}
export function serializeFeedQuery(q: FeedQuery) {
  const params = new URLSearchParams({limit: String(q.limit), offset: String(q.offset), sort: q.sort})
  for (const key of ['search','title','content','tags','since','until'] as const) {
    const value = q[key].trim()
    if (value) params.set(key, value)
  }
  return params.toString()
}

function positiveId(value: unknown): number | undefined {
  const n = typeof value === 'string' ? Number(value) : value
  return typeof n === 'number' && Number.isSafeInteger(n) && n > 0 ? n : undefined
}
function tokenUserId(token: string): number | undefined {
  // Unverified JWT payload is used only to choose a profile URL, never for authorization.
  try {
    const part = token.split('.')[1]
    if (!part) return
    const claims = JSON.parse(atob(part.replace(/-/g, '+').replace(/_/g, '/')))
    return positiveId(claims.sub ?? claims.user_id ?? claims.userID ?? claims.id)
  } catch { return undefined }
}
export function normalizeLogin(payload: any): {token: string; user?: User; id?: number} {
  const token = typeof payload === 'string' ? payload :
    payload?.access_token ?? payload?.accessToken ?? payload?.token ?? payload?.jwt
  if (typeof token !== 'string' || !token) {
    throw new Error('Login response must include a token. Check the backend response contract.')
  }
  const rawUser = payload?.user
  const id = positiveId(rawUser?.id ?? payload?.user_id ?? payload?.id) ?? tokenUserId(token)
  const user = rawUser && id && typeof rawUser.username === 'string' ? { ...rawUser, id } as User : undefined
  return {token, user, id}
}

export const api = {
  register: (payload: RegistrationPayload) => request<User>('/v1/auth/register', {method:'POST',body:payload}),
  activate: (token: string) => request<void>('/v1/auth/activate', {method:'POST', body:{token}}),
  login: async (email: string, password: string): Promise<Session> => {
    let payload: unknown
    try {
      payload = await request<unknown>(loginPath, {method:'POST',body:{email,password}})
    } catch (error) {
      if (error instanceof ApiError && (error.status === 404 || error.status === 405)) {
        throw new Error('Login endpoint not available. Confirm the route in your Swagger docs and VITE_LOGIN_PATH.')
      }
      throw error
    }
    const result = normalizeLogin(payload)
    const user = result.user ?? await request<User>(result.id ? `/v1/users/${result.id}` : mePath, {token:result.token})
    if (!positiveId(user?.id) || !user.username) throw new Error('Login succeeded but the user profile was not returned.')
    return {user,token:result.token}
  },
  profile: (id: number, token?: string, signal?: AbortSignal) => request<User>(`/v1/users/${id}`, {token,signal}),
  feed: (id: number, q: FeedQuery, token?: string, signal?: AbortSignal) =>
    request<Post[]>(`/v1/users/${id}/feed?${serializeFeedQuery(q)}`, {token,signal}),
  post: (id: number, token?: string, signal?: AbortSignal) => request<Post>(`/v1/posts/${id}`, {token,signal}),
  createPost: (payload: PostPayload, token?: string) => request<Post>('/v1/posts/', {method:'POST',body:payload,token}),
  updatePost: (id: number, payload: Partial<PostPayload>, token?: string) =>
    request<Post>(`/v1/posts/${id}`, {method:'PATCH',body:payload,token}),
  deletePost: (id: number, token?: string) => request<void>(`/v1/posts/${id}`, {method:'DELETE',token}),
  comment: (id: number, content: string, token?: string) =>
    request<Comment>(`/v1/posts/${id}/comments`, {method:'POST',body:{content},token}),
  follow: (target: number, actor: number, token?: string) =>
    request<void>(`/v1/users/${target}/follow`, {method:'PUT',body:{user_id:actor},token}),
  unfollow: (target: number, actor: number, token?: string) =>
    request<void>(`/v1/users/${target}/unfollow`, {method:'PUT',body:{user_id:actor},token}),
}
export function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : 'Something went wrong.'
}
