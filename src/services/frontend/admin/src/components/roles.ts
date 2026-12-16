import type { BuiltInRole, Member } from '../api/tenants'

export const roleNames: Record<Member['role'], string> = {
  tenant_admin: 'Tenant admin',
  member: 'Member',
  custom: 'Custom role',
}

export const roleOptions: { value: BuiltInRole; label: string }[] = [
  { value: 'tenant_admin', label: roleNames.tenant_admin },
  { value: 'member', label: roleNames.member },
]
