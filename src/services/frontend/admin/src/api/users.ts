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
export function listUsers(query: string, pageToken: string) {
  const params = new URLSearchParams()
  if (query) params.set('query', query)
  if (pageToken) params.set('page_token', pageToken)
  const search = params.toString()
  return request<UserPageOf>('GET', `/v1/platform/users${search ? `?${search}` : ''}`)
}
