import { Select, Spin, Typography } from 'antd'
import { Link, useNavigate, useParams } from 'react-router'
import { listMyTenants } from '../api/tenants'
import { LoadError } from '../components/LoadError'
import { Shell } from '../components/Shell'
import { useLoad } from '../components/useLoad'

/** One tenant, the one in the address: two browser tabs can show two tenants. */
export function TenantPage() {
  const { tenantId = '' } = useParams()
  const navigate = useNavigate()
  const { data: tenants, error, loading, retry } = useLoad(listMyTenants)
  const tenant = tenants?.find(({ id }) => id === tenantId.toLowerCase())

  if (loading) {
    return (
      <Shell>
        <Spin className="page-spin" description="Loading the tenant" />
      </Shell>
    )
  }
  if (error !== undefined) {
    return (
      <Shell>
        <LoadError error={error} failed="The tenant could not be loaded." onRetry={retry} />
      </Shell>
    )
  }
  if (!tenants || !tenant) {
    return (
      <Shell>
        <Typography.Title level={1}>Tenant not found</Typography.Title>
        <Typography.Paragraph>
          It does not exist, is suspended, or you are not a member of it. <Link to="/">Choose another tenant</Link>
        </Typography.Paragraph>
      </Shell>
    )
  }
  return (
    <Shell
      tab={
        tenants.length > 1 ? (
          <Select
            aria-label="Switch tenant"
            variant="borderless"
            value={tenant.id}
            options={tenants.map(({ id, name }) => ({ value: id, label: name }))}
            onChange={(id) => navigate(`/tenants/${id}`)}
          />
        ) : (
          tenant.name
        )
      }
    >
      <Typography.Title level={1}>{tenant.name}</Typography.Title>
      <Typography.Paragraph>Folders and documents are not available yet.</Typography.Paragraph>
    </Shell>
  )
}
