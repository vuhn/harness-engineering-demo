import { Spin, Typography } from 'antd'
import { Link } from 'react-router'
import { listMyTenants, type MyTenant } from '../api/tenants'
import { LoadError } from '../components/LoadError'
import { Shell } from '../components/Shell'
import { useLoad } from '../components/useLoad'

const roleNames: Record<MyTenant['role'], string> = {
  tenant_admin: 'Tenant admin',
  member: 'Member',
  custom: 'Custom role',
}

/** The tenant choice: where a signed-in user starts. */
export function TenantsPage() {
  const { data: tenants, error, loading, retry } = useLoad(listMyTenants)
  return (
    <Shell>
      <Typography.Title level={1}>Choose a tenant</Typography.Title>
      {loading && <Spin className="page-spin" description="Loading your tenants" />}
      {error !== undefined && <LoadError error={error} failed="Your tenants could not be loaded." onRetry={retry} />}
      {tenants?.length === 0 && (
        <Typography.Paragraph>
          You are not in an active tenant yet. Ask your administrator to add you, then reload this page.
        </Typography.Paragraph>
      )}
      {tenants && tenants.length > 0 && (
        <ul className="tenant-list">
          {tenants.map((tenant) => (
            <li key={tenant.id}>
              <Link to={`/tenants/${tenant.id}`}>
                <span className="tenant-name">{tenant.name}</span>
                <span>{roleNames[tenant.role]}</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </Shell>
  )
}
