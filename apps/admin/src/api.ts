export type Session = {
  token: string
  expires_at: number
  user: { id: string; email: string }
}

export type Status = 'pending_review' | 'published' | 'review_rejected' | 'taken_down'
export type Action = 'approve' | 'reject' | 'take_down'

export type Video = {
  id: string
  author_id: string
  school_id: string
  school_name: string
  description: string
  duration_ms: number
  status: Status
  submitted_at: number
  review_reason: string
}

export type Page = { items: Video[]; next_cursor: string }

const messages: Record<string, string> = {
  AUTH_FAILED: '邮箱或密码错误',
  ADMIN_REQUIRED: '这个账号没有审核权限，请使用管理员账号登录。',
  ACCOUNT_DISABLED: '当前账号已停用',
  UNAUTHENTICATED: '登录已过期，请重新登录。',
  RATE_LIMITED: '请求过于频繁，请稍后再试。',
  SCHOOL_UNAVAILABLE: '作品所属学校已停用，无法通过审核。',
  PREVIEW_UNAVAILABLE: '封面或成片暂不可用，请稍后刷新。',
  INVALID_ARGUMENT: '请检查输入内容。',
}

export class ApiError extends Error {
  constructor(readonly code: string) {
    super(messages[code] || '服务暂时不可用，请稍后重试。')
  }
}

export function message(error: unknown) {
  return error instanceof ApiError ? error.message : '无法连接服务，请检查网络后重试。'
}

async function request(path: string, token?: string, signal?: AbortSignal, body?: object) {
  const headers = new Headers()
  if (token) headers.set('Authorization', 'Bearer ' + token)
  if (body) headers.set('Content-Type', 'application/json')
  const response = await fetch('/api/v1/' + path, {
    method: body ? 'POST' : 'GET', headers, signal, redirect: 'error',
    cache: 'no-store', body: JSON.stringify(body),
  })
  if (!response.ok) {
    const data = await response.json().catch(() => null)
    throw new ApiError(data?.code ?? (response.status === 401 ? 'UNAUTHENTICATED' : 'HTTP_ERROR'))
  }
  return response
}

async function data<T>(response: Response): Promise<T> {
  const result = await response.json()
  if (result.code !== 'OK') throw new ApiError(result.code)
  return result.data
}

export async function login(email: string, password: string) {
  return data<Session>(await request('auth/login/password', undefined, undefined, { email, password }))
}

export async function logout(token: string) {
  await request('auth/logout', token, undefined, {})
}

export async function list(token: string, status: Status, before: string, signal: AbortSignal) {
  const query = new URLSearchParams({ status })
  if (before) query.set('before', before)
  return data<Page>(await request('admin/videos?' + query, token, signal))
}

export async function review(token: string, id: string, action: Action, reason: string) {
  await request('admin/videos/' + id + '/review', token, undefined, { action, reason })
}

export async function media(token: string, id: string, kind: 'cover' | 'playback', signal: AbortSignal) {
  const response = await request('videos/' + id + '/' + kind, token, signal)
  return response.blob()
}
