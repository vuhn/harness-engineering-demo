import { Button, Segmented, Space, Typography } from 'antd'
import { useState } from 'react'
import type { Tenant } from '../api/tenants'
import { TenantList } from '../components/TenantList'

const filters: { label: string; value: '' | Tenant['status'] }[] = [
  { label: 'All', value: '' },
  { label: 'Active', value: 'active' },
  { label: 'Suspended', value: 'suspended' },
]

export function TenantsPage() {
  const [status, setStatus] = useState<'' | Tenant['status']>('')
  // The tokens of the pages walked so far; the last one is the page shown.
  const [trail, setTrail] = useState([''])

  return (
    <div>
      <Typography.Title level={1}>Tenants</Typography.Title>
      <Segmented
        aria-label="Status"
        className="list-filter"
        options={filters}
        value={status}
        onChange={(value) => {
          setStatus(value)
          setTrail([''])
        }}
      />
      <TenantList
        status={status}
        pageToken={trail[trail.length - 1]}
        footer={(next) => (
          <Space className="list-pager">
            <Button disabled={trail.length === 1} onClick={() => setTrail(trail.slice(0, -1))}>
              Previous page
            </Button>
            <Button disabled={!next} onClick={() => setTrail([...trail, next])}>
              Next page
            </Button>
          </Space>
        )}
      />
    </div>
  )
}
