import { Button, Input, Space, Table, Typography, type TableColumnsType } from 'antd'
import { useCallback, useState } from 'react'
import { listUsers, type User } from '../api/users'
import { LoadError } from '../components/LoadError'
import { useLoad } from '../components/useLoad'
import { platformAdmin, userStatus } from '../components/userTags'

const columns: TableColumnsType<User> = [
  { title: 'Username', dataIndex: 'username' },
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

  return (
    <div>
      <Typography.Title level={1}>Users</Typography.Title>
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
