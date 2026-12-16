import { Alert, Button, Select, Space, Table, Typography, type TableColumnsType } from 'antd'
import { useCallback, useState } from 'react'
import { Link } from 'react-router'
import { changeMemberRole, listMembers, removeMember, type BuiltInRole, type Member } from '../api/tenants'
import { AddMemberForm } from './AddMemberForm'
import { ConfirmDialog } from './ConfirmDialog'
import { explain } from './explain'
import { LoadError } from './LoadError'
import { roleNames, roleOptions } from './roles'
import { useLoad } from './useLoad'
import { userStatus } from './userTags'

interface Props {
  tenantId: string
  /** Told after a member was added, changed or removed. */
  onChanged: () => void
}

/** The members of the tenant: add one, change a role, remove one. */
export function TenantMembers({ tenantId, onChanged }: Props) {
  // The tokens of the pages walked so far; the last one is the page shown.
  const [trail, setTrail] = useState([''])
  const pageToken = trail[trail.length - 1]
  const load = useCallback(() => listMembers(tenantId, pageToken), [tenantId, pageToken])
  const { loading, data, error, retry, replace } = useLoad(load)
  const [removing, setRemoving] = useState<Member>()
  const [failed, setFailed] = useState('')
  const [busy, setBusy] = useState(false)

  const changed = () => {
    retry()
    onChanged()
  }

  const changeRole = async (member: Member, role: BuiltInRole) => {
    setBusy(true)
    setFailed('')
    try {
      const answer = await changeMemberRole(tenantId, member.user_id, role)
      if (data) {
        replace({ ...data, members: data.members.map((m) => (m.user_id === member.user_id ? answer.member : m)) })
      }
      onChanged()
    } catch (e) {
      // the row still shows the role the member has
      setFailed(explain(e, 'You are not allowed to change roles.', 'The role could not be changed.'))
    }
    setBusy(false)
  }

  const remove = async (member: Member) => {
    try {
      await removeMember(tenantId, member.user_id)
      changed()
      return ''
    } catch (e) {
      return explain(e, 'You are not allowed to remove members.', 'The member could not be removed.')
    }
  }

  const columns: TableColumnsType<Member> = [
    {
      title: 'Username',
      dataIndex: 'username',
      render: (name: string, member) => <Link to={`/users/${member.user_id}`}>{name}</Link>,
    },
    { title: 'Display name', dataIndex: 'display_name' },
    { title: 'User status', dataIndex: 'user_status', render: userStatus },
    {
      title: 'Role',
      dataIndex: 'role',
      render: (role: Member['role'], member) => (
        <Select
          aria-label={`Role of ${member.username}`}
          className="role-select"
          // a custom role is shown, and is not among the choices
          value={role === 'custom' ? { value: role, label: roleNames.custom } : { value: role, label: roleNames[role] }}
          labelInValue
          options={roleOptions}
          onChange={(next) => changeRole(member, next.value as BuiltInRole)}
          disabled={busy}
        />
      ),
    },
    {
      title: '',
      key: 'actions',
      render: (_, member) => (
        <Button danger aria-label={`Remove ${member.username}`} onClick={() => setRemoving(member)}>
          Remove
        </Button>
      ),
    },
  ]

  return (
    <>
      <Typography.Title level={2}>Members</Typography.Title>
      {failed && <Alert type="error" showIcon title={failed} className="form-alert" />}
      {error !== undefined ? (
        <LoadError
          error={error}
          forbidden="You are not allowed to see members."
          failed="Members could not be loaded."
          onRetry={retry}
        />
      ) : (
        <>
          <Table
            rowKey="user_id"
            columns={columns}
            dataSource={data?.members}
            loading={loading}
            locale={{ emptyText: 'No members.' }}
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
      <Typography.Title level={3}>Add a member</Typography.Title>
      <AddMemberForm tenantId={tenantId} onAdded={changed} />
      {removing && (
        <ConfirmDialog
          title={`Remove ${removing.username}?`}
          okText="Remove"
          onConfirm={() => remove(removing)}
          onClose={() => setRemoving(undefined)}
        >
          <p>They lose access to this tenant. Their account stays.</p>
        </ConfirmDialog>
      )}
    </>
  )
}
