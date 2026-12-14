import { Typography } from 'antd'
import { Link } from 'react-router'
import { TenantList } from '../components/TenantList'

export function HomePage() {
  return (
    <div>
      <Typography.Title level={1}>Platform overview</Typography.Title>
      <Typography.Paragraph type="secondary">
        You manage tenants, users and memberships. Documents stay private to each tenant's members.
      </Typography.Paragraph>
      <Typography.Title level={2}>Tenants</Typography.Title>
      <TenantList
        status=""
        pageToken=""
        footer={(next) => (
          <Typography.Paragraph className="list-pager">
            <Link to="/tenants">{next ? 'Showing the first 50. See all tenants' : 'Open the tenant list'}</Link>
          </Typography.Paragraph>
        )}
      />
    </div>
  )
}
