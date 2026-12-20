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

// Only notify the UI when a request that carried a token was rejected.
const unauthorizedListeners = new Set<(token: string) => void>()
export function onUnauthorized(listener: (token: string) => void) {
  unauthorizedListeners.add(listener)
  return () => { unauthorizedListeners.delete(listener) }
}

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
    if (response.status === 401 && token) {
      for (const listener of unauthorizedListeners) listener(token)
    }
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

export function normalizeLogin(payload: unknown): {token: string} {
  if (!payload || typeof payload !== 'object') {
    throw new Error('Login response must include a token.')
  }
  const data = payload as { token?: unknown; token_type?: unknown }
  if (typeof data.token !== 'string' || !data.token.trim() || /\s/.test(data.token)) {
    throw new Error('Login response must include a valid token.')
  }
  if (data.token_type !== undefined &&
      (typeof data.token_type !== 'string' || data.token_type.toLowerCase() !== 'bearer')) {
    throw new Error('Unsupported login token type.')
  }
  return {token: data.token}
}

async function getCurrentUser(token: string): Promise<User> {
  const user = await request<User>(mePath, {token})
  // The identity comes from the authenticated Go endpoint, not a client-decoded JWT.
  if (!user || !Number.isSafeInteger(user.id) || user.id <= 0 ||
      typeof user.username !== 'string' || !user.username.trim() ||
      user.is_active !== true) {
    throw new Error('The API did not return an active user profile.')
  }
  return user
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
    const {token} = normalizeLogin(payload)
    // Complete the sign-in only after the backend authenticates GET /users/me.
    const user = await getCurrentUser(token)
    return {user,token}
  },
  me: getCurrentUser,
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
