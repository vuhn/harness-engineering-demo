import { Alert, Table, Tag, Typography, type TableColumnsType } from 'antd'
import { platformAdminCount, tenants, userCount, type Tenant } from '../data/sample'

const columns: TableColumnsType<Tenant> = [
  { title: 'Tenant', dataIndex: 'name' },
  {
    title: 'Status',
    dataIndex: 'status',
    render: (status: Tenant['status']) =>
      status === 'active' ? <Tag color="green">Active</Tag> : <Tag color="orange">Suspended</Tag>,
  },
  { title: 'Tenant admins', dataIndex: 'tenantAdmins', align: 'right' },
  { title: 'Members', dataIndex: 'members', align: 'right' },
]

const count = (n: number, noun: string) => `${n} ${noun}${n === 1 ? '' : 's'}`

export function HomePage() {
  return (
    <div>
      <Typography.Title level={1}>Platform overview</Typography.Title>
      <Typography.Paragraph className="page-summary">
        {count(tenants.length, 'tenant')}, {count(userCount, 'user')} and{' '}
        {count(platformAdminCount, 'platform admin')}.
      </Typography.Paragraph>
      <Typography.Paragraph type="secondary">
        You manage tenants, users and memberships. Documents stay private to each tenant's members.
      </Typography.Paragraph>
      <Alert type="info" showIcon title="This page shows sample data. It is not connected to the API yet." />
      <Typography.Title level={2}>Tenants</Typography.Title>
      <Table rowKey="id" columns={columns} dataSource={tenants} pagination={false} scroll={{ x: true }} />
    </div>
  )
}
