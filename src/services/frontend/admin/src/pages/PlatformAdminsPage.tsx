import { Button, Space, Table, Typography, type TableColumnsType } from 'antd'
import { useCallback, useState } from 'react'
import { Link } from 'react-router'
import { listUsers, revokePlatformAdmin, type User } from '../api/users'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { explain } from '../components/explain'
import { GrantAdminForm } from '../components/GrantAdminForm'
import { LoadError } from '../components/LoadError'
import { useLoad } from '../components/useLoad'
import { userStatus } from '../components/userTags'

export function PlatformAdminsPage() {
  // The tokens of the pages walked so far; the last one is the page shown.
  const [trail, setTrail] = useState([''])
  const pageToken = trail[trail.length - 1]
  const load = useCallback(() => listUsers('', pageToken, { platformAdmin: true }), [pageToken])
  const { loading, data, error, retry } = useLoad(load)
  const [revoking, setRevoking] = useState<User>()
  // Whether the last answer was a list: who may not list is offered no change.
  const [listed, setListed] = useState(false)
  if (data && !listed) setListed(true)
  if (error !== undefined && listed) setListed(false)

  // The list is read again from its start, since its pages have moved.
  const changed = () => {
    if (trail.length === 1) retry()
    else setTrail([''])
  }

  const revoke = async (user: User) => {
    try {
      await revokePlatformAdmin(user.id)
      changed()
      return ''
    } catch (e) {
      return explain(e, 'You are not allowed to revoke the role.', 'The role could not be revoked.')
    }
  }

  const columns: TableColumnsType<User> = [
    { title: 'Username', dataIndex: 'username', render: (name: string, user) => <Link to={`/users/${user.id}`}>{name}</Link> },
    { title: 'Display name', dataIndex: 'display_name' },
    { title: 'Status', dataIndex: 'status', render: userStatus },
    {
      title: '',
      key: 'actions',
      render: (_, user) => (
        <Button danger aria-label={`Revoke ${user.username}`} onClick={() => setRevoking(user)}>
          Revoke
        </Button>
      ),
    },
  ]

  return (
    <div>
      <Typography.Title level={1}>Platform admins</Typography.Title>
      {error !== undefined ? (
        <LoadError
          error={error}
          forbidden="You are not allowed to see platform admins."
          failed="Platform admins could not be loaded."
          onRetry={retry}
        />
      ) : (
        <>
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data?.users}
            loading={loading}
            locale={{ emptyText: 'No platform admins.' }}
            pagination={false}
            scroll={{ x: true }}
          />
          {data && (
            <Space className="list-pager">
              <Button disabled={trail.length === 1} onClick={() => setTrail(trail.slice(0, -1))}>
                Previous page
              </Button>
              <Button disabled={!data.next_page_token} onClick={() => setTrail([...trail, data.next_page_token])}>
                Next page
              </Button>
            </Space>
          )}
        </>
      )}
      {listed && (
        <>
          <Typography.Title level={2}>Add a platform admin</Typography.Title>
          <GrantAdminForm onGranted={changed} />
        </>
      )}
      {revoking && (
        <ConfirmDialog
          title={`Revoke the role of ${revoking.username}?`}
          okText="Revoke"
          onConfirm={() => revoke(revoking)}
          onClose={() => setRevoking(undefined)}
        >
          <p>They can no longer manage the platform. Their account stays.</p>
        </ConfirmDialog>
      )}
    </div>
  )
}
