import { Alert, Descriptions, Spin, Table, Tag, Typography, type TableColumnsType } from 'antd'
import { useCallback } from 'react'
import { Link, useParams } from 'react-router'
import { ApiError } from '../api/client'
import { getUser, type Membership } from '../api/users'
import { LoadError } from '../components/LoadError'
import { RenameUserForm } from '../components/RenameUserForm'
import { roleNames } from '../components/roles'
import { useLoad } from '../components/useLoad'
import { UserStatusActions } from '../components/UserStatusActions'
import { platformAdmin, userStatus } from '../components/userTags'

const columns: TableColumnsType<Membership> = [
  { title: 'Tenant', dataIndex: 'tenant_name' },
  {
    title: 'Tenant status',
    dataIndex: 'tenant_status',
    render: (status: Membership['tenant_status']) =>
      status === 'active' ? <Tag color="green">Active</Tag> : <Tag color="orange">Suspended</Tag>,
  },
  { title: 'Role', dataIndex: 'role', render: (role: Membership['role']) => roleNames[role] },
]

// api answers 400 for an address that is not an ID, which names no user either.
const unknown = (error: unknown) => error instanceof ApiError && (error.status === 404 || error.status === 400)

export function UserPage() {
  const { userId = '' } = useParams()
  const load = useCallback(() => getUser(userId), [userId])
  const { loading, data, error, retry, replace } = useLoad(load)

  return (
    <div>
      <Link to="/users">All users</Link>
      {loading && <Spin className="page-spin" />}
      {unknown(error) ? (
        <Alert type="warning" showIcon title="User not found." />
      ) : (
        error !== undefined && (
          <LoadError
            error={error}
            forbidden="You are not allowed to see users."
            failed="The user could not be loaded."
            onRetry={retry}
          />
        )
      )}
      {data && (
        <>
          <Typography.Title level={1}>{data.user.display_name}</Typography.Title>
          <Descriptions
            column={1}
            items={[
              { key: 'username', label: 'Username', children: data.user.username },
              {
                key: 'status',
                label: 'Status',
                children: (
                  <>
                    {userStatus(data.user.status)}
                    {platformAdmin(data.user.platform_admin)}
                  </>
                ),
              },
              { key: 'created', label: 'Created', children: new Date(data.user.created_at).toLocaleDateString() },
            ]}
          />
          <UserStatusActions key={data.user.id} user={data.user} onChanged={(user) => replace({ ...data, user })} />
          <Typography.Title level={2}>Tenants</Typography.Title>
          <Table
            rowKey="tenant_id"
            columns={columns}
            dataSource={data.memberships}
            locale={{ emptyText: 'Not a member of any tenant.' }}
            pagination={false}
            scroll={{ x: true }}
          />
          <Typography.Title level={2}>Edit</Typography.Title>
          <RenameUserForm key={data.user.id} user={data.user} onSaved={(user) => replace({ ...data, user })} />
        </>
      )}
    </div>
  )
}
