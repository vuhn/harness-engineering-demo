import { request } from './client'

export interface User {
  id: string
  username: string
  display_name: string
  status: 'active' | 'deactivated'
  platform_admin: boolean
  created_at: string
}

export interface UserPageOf {
  users: User[]
  /** '' on the last page. */
  next_page_token: string
}

/** One page of users, ordered by username. query is part of a username or display name; '' lists all. */
export function listUsers(query: string, pageToken: string, filter: { platformAdmin?: boolean } = {}) {
  const params = new URLSearchParams()
  if (query) params.set('query', query)
  if (filter.platformAdmin !== undefined) params.set('platform_admin', String(filter.platformAdmin))
  if (pageToken) params.set('page_token', pageToken)
  const search = params.toString()
  return request<UserPageOf>('GET', `/v1/platform/users${search ? `?${search}` : ''}`)
}

export interface Membership {
  tenant_id: string
  tenant_name: string
  tenant_status: 'active' | 'suspended'
  role: 'tenant_admin' | 'member' | 'custom'
}

export interface UserDetail {
  user: User
  memberships: Membership[]
}

export interface NewUser {
  username: string
  display_name: string
  password: string
}

const userPath = (id: string) => `/v1/platform/users/${encodeURIComponent(id)}`

export const getUser = (id: string) => request<UserDetail>('GET', userPath(id))

export const createUser = (user: NewUser) => request<{ user: User }>('POST', '/v1/platform/users', user)

export const editUser = (id: string, displayName: string) =>
  request<{ user: User }>('PATCH', userPath(id), { display_name: displayName })

export const deactivateUser = (id: string) => request<{ user: User }>('POST', `${userPath(id)}:deactivate`, {})

export const reactivateUser = (id: string) => request<{ user: User }>('POST', `${userPath(id)}:reactivate`, {})

const adminPath = (id: string) => `/v1/platform/admins/${encodeURIComponent(id)}`

export const grantPlatformAdmin = (id: string) => request<{ user: User }>('PUT', adminPath(id))

export const revokePlatformAdmin = (id: string) => request<{ user: User }>('DELETE', adminPath(id))
