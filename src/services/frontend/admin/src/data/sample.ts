// Hardcoded sample data, sized like the demo data in docs/features-list.md.
// Replace with calls to the REST gateway when its platform routes exist.
export interface Tenant {
  id: string
  name: string
  status: 'active' | 'suspended'
  tenantAdmins: number
  members: number
}

export const tenants: Tenant[] = [
  { id: 'blue-harbor', name: 'Blue Harbor', status: 'active', tenantAdmins: 2, members: 6 },
  { id: 'cedar-works', name: 'Cedar Works', status: 'active', tenantAdmins: 1, members: 5 },
  { id: 'northfield', name: 'Northfield', status: 'suspended', tenantAdmins: 1, members: 4 },
]

// Users can belong to several tenants, so this is not the sum of the members.
export const userCount = 12
export const platformAdminCount = 1
