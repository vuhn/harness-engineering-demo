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
