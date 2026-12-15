import { Button, Flex, Input, Space, Table, Typography, type TableColumnsType } from 'antd'
import { useCallback, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { listUsers, type User } from '../api/users'
import { CreateUserDialog } from '../components/CreateUserDialog'
import { LoadError } from '../components/LoadError'
import { useLoad } from '../components/useLoad'
import { platformAdmin, userStatus } from '../components/userTags'

const columns: TableColumnsType<User> = [
  { title: 'Username', dataIndex: 'username', render: (name: string, user) => <Link to={`/users/${user.id}`}>{name}</Link> },
  { title: 'Display name', dataIndex: 'display_name' },
  { title: 'Status', dataIndex: 'status', render: userStatus },
  { title: 'Role', dataIndex: 'platform_admin', render: platformAdmin },
]

export function UsersPage() {
  const [query, setQuery] = useState('')
  // The tokens of the pages walked so far; the last one is the page shown.
  const [trail, setTrail] = useState([''])
  const pageToken = trail[trail.length - 1]
  const load = useCallback(() => listUsers(query, pageToken), [query, pageToken])
  const { loading, data, error, retry } = useLoad(load)
  const [creating, setCreating] = useState(false)
  // Whether the last answer was a list: who may not list may not create. It
  // holds while the next page or search loads.
  const [listed, setListed] = useState(false)
  if (data && !listed) setListed(true)
  if (error !== undefined && listed) setListed(false)
  const navigate = useNavigate()

  return (
    <div>
      <Flex justify="space-between" align="center" gap="middle" wrap>
        <Typography.Title level={1}>Users</Typography.Title>
        {listed && (
          <Button type="primary" onClick={() => setCreating(true)}>
            New user
          </Button>
        )}
      </Flex>
      {creating && <CreateUserDialog onClose={() => setCreating(false)} onCreated={(id) => navigate(`/users/${id}`)} />}
      <Input.Search
        className="list-filter list-search"
        aria-label="Search by username or display name"
        placeholder="Search by username or display name"
        enterButton="Search"
        allowClear
        maxLength={200}
        onSearch={(value) => {
          setQuery(value)
          setTrail([''])
        }}
      />
      {error !== undefined ? (
        <LoadError
          error={error}
          forbidden="You are not allowed to see users."
          failed="Users could not be loaded."
          onRetry={retry}
        />
      ) : (
        <>
          <Table
            rowKey="id"
            columns={columns}
            dataSource={data?.users}
            loading={loading}
            locale={{ emptyText: 'No users.' }}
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
    </div>
  )
}
