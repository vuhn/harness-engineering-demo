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
