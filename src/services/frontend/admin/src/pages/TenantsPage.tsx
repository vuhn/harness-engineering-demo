import { Button, Flex, Segmented, Space, Typography } from 'antd'
import { useState } from 'react'
import type { Tenant } from '../api/tenants'
import { CreateTenantDialog } from '../components/CreateTenantDialog'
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
  const [creating, setCreating] = useState(false)
  // Counts the tenants made here, to load the list again after each.
  const [created, setCreated] = useState(0)
  // Whether the list could be read: who may not list is offered no "New tenant".
  const [listed, setListed] = useState(false)

  return (
    <div>
      <Flex justify="space-between" align="center" gap="middle" wrap>
        <Typography.Title level={1}>Tenants</Typography.Title>
        {listed && (
          <Button type="primary" onClick={() => setCreating(true)}>
            New tenant
          </Button>
        )}
      </Flex>
      {creating && (
        <CreateTenantDialog
          onClose={() => setCreating(false)}
          onCreated={() => {
            setCreating(false)
            setCreated(created + 1)
            setTrail([''])
          }}
        />
      )}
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
        key={created}
        status={status}
        onListed={setListed}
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
