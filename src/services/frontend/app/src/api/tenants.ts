import { request } from './client'

export interface MyTenant {
  id: string
  name: string
  /** The caller's role in it. */
  role: 'tenant_admin' | 'member' | 'custom'
}

interface MyTenantPage {
  tenants: MyTenant[]
  /** '' on the last page. */
  next_page_token: string
}

/** Every active tenant of the caller, ordered by name: all pages, so that the switch is complete. */
export async function listMyTenants() {
  const tenants: MyTenant[] = []
  let pageToken = ''
  do {
    const query = new URLSearchParams({ page_size: '100' })
    if (pageToken) query.set('page_token', pageToken)
    // Each page needs the token of the one before.
    const page = await request<MyTenantPage>('GET', `/v1/tenants?${query}`)
    tenants.push(...page.tenants)
    pageToken = page.next_page_token
  } while (pageToken)
  return tenants
}
