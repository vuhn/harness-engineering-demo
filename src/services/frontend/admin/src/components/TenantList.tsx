import { Alert, Button, Table, type TableColumnsType } from 'antd'
import { useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { ApiError } from '../api/client'
import { listTenants, type Tenant, type TenantPage } from '../api/tenants'
import { tenantStatus } from './tenantTags'

const columns: TableColumnsType<Tenant> = [
  { title: 'Tenant', dataIndex: 'name', render: (name: string, tenant) => <Link to={`/tenants/${tenant.id}`}>{name}</Link> },
  { title: 'Status', dataIndex: 'status', render: tenantStatus },
  { title: 'Tenant admins', dataIndex: 'tenant_admin_count', align: 'right' },
  { title: 'Members', dataIndex: 'member_count', align: 'right' },
]

interface Answer {
  /** The request this answers, so that a late answer is never shown for another. */
  asked: string
  page?: TenantPage
  error?: unknown
}

const explain = (error: unknown) => {
  if (!(error instanceof ApiError)) return 'Tenants could not be loaded.'
  if (error.status === 403) return 'You are not allowed to see tenants.'
  return error.message
}

interface Props {
  status: '' | Tenant['status']
  pageToken: string
  /** Shown under the table, with the token of the next page ('' on the last). */
  footer?: (nextPageToken: string) => ReactNode
  /** Told whether the last answer was a list. */
  onListed?: (listed: boolean) => void
}

/** One page of tenants from the API, in its loading, failed, empty or filled state. */
export function TenantList({ status, pageToken, footer, onListed }: Props) {
  const [attempt, setAttempt] = useState(0)
  const [answer, setAnswer] = useState<Answer>()
  const asked = `${status}|${pageToken}|${attempt}`

  useEffect(() => {
    let current = true
    listTenants(status, pageToken).then(
      (page) => {
        if (!current) return
        setAnswer({ asked, page })
        onListed?.(true)
      },
      (error: unknown) => {
        if (!current) return
        setAnswer({ asked, error })
        onListed?.(false)
      },
    )
    return () => {
      current = false
    }
  }, [status, pageToken, asked, onListed])

  const loading = answer?.asked !== asked
  if (!loading && answer.error !== undefined) {
    const forbidden = answer.error instanceof ApiError && answer.error.status === 403
    return (
      <Alert
        type={forbidden ? 'warning' : 'error'}
        showIcon
        title={explain(answer.error)}
        action={!forbidden && <Button onClick={() => setAttempt(attempt + 1)}>Try again</Button>}
      />
    )
  }
  const page = loading ? undefined : answer.page
  return (
    <>
      <Table
        rowKey="id"
        columns={columns}
        dataSource={page?.tenants}
        loading={loading}
        locale={{ emptyText: 'No tenants.' }}
        pagination={false}
        scroll={{ x: true }}
      />
      {page && footer?.(page.next_page_token)}
    </>
  )
}
