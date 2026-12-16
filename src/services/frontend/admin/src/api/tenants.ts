import { request } from './client'

export interface Tenant {
  id: string
  name: string
  status: 'active' | 'suspended'
  tenant_admin_count: number
  member_count: number
  created_at: string
}

export interface TenantPage {
  tenants: Tenant[]
  /** '' on the last page. */
  next_page_token: string
}

/** One page of tenants, ordered by name. status '' lists active and suspended. */
export function listTenants(status: '' | Tenant['status'], pageToken: string) {
  const query = new URLSearchParams()
  if (status) query.set('status', status)
  if (pageToken) query.set('page_token', pageToken)
  const search = query.toString()
  return request<TenantPage>('GET', `/v1/platform/tenants${search ? `?${search}` : ''}`)
}

export interface TenantDetail {
  tenant: Tenant
  assistant_enabled: boolean
}

const tenantPath = (id: string) => `/v1/platform/tenants/${encodeURIComponent(id)}`

export const getTenant = (id: string) => request<TenantDetail>('GET', tenantPath(id))

export const createTenant = (name: string, adminUserId: string) =>
  request<{ tenant: Tenant }>('POST', '/v1/platform/tenants', { name, admin_user_id: adminUserId })

export const renameTenant = (id: string, name: string) =>
  request<{ tenant: Tenant }>('PATCH', tenantPath(id), { name })

export const setTenantAssistant = (id: string, enabled: boolean) =>
  request<{ tenant: Tenant }>('PUT', `${tenantPath(id)}/assistant`, { enabled })

export const suspendTenant = (id: string) => request<{ tenant: Tenant }>('POST', `${tenantPath(id)}:suspend`, {})

export const reactivateTenant = (id: string) => request<{ tenant: Tenant }>('POST', `${tenantPath(id)}:reactivate`, {})

export const deleteTenant = (id: string, confirmName: string) =>
  request<object>('POST', `${tenantPath(id)}:delete`, { confirm_name: confirmName })

export interface Member {
  user_id: string
  username: string
  display_name: string
  user_status: 'active' | 'deactivated'
  role: 'tenant_admin' | 'member' | 'custom'
}

/** The roles that can be given to a member: a custom role cannot. */
export type BuiltInRole = 'tenant_admin' | 'member'

export interface MemberPage {
  members: Member[]
  /** '' on the last page. */
  next_page_token: string
}

const memberPath = (tenantId: string, userId: string) => `${tenantPath(tenantId)}/members/${encodeURIComponent(userId)}`

/** One page of members, ordered by username. */
export function listMembers(tenantId: string, pageToken: string) {
  const search = pageToken ? `?${new URLSearchParams({ page_token: pageToken })}` : ''
  return request<MemberPage>('GET', `${tenantPath(tenantId)}/members${search}`)
}

export const addMember = (tenantId: string, userId: string, role: BuiltInRole) =>
  request<{ member: Member }>('POST', `${tenantPath(tenantId)}/members`, { user_id: userId, role })

export const changeMemberRole = (tenantId: string, userId: string, role: BuiltInRole) =>
  request<{ member: Member }>('PATCH', memberPath(tenantId, userId), { role })

export const removeMember = (tenantId: string, userId: string) => request<object>('DELETE', memberPath(tenantId, userId))
