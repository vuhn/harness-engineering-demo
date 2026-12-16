import { Alert, Descriptions, Spin, Typography } from 'antd'
import { useCallback } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { ApiError } from '../api/client'
import { getTenant, type Tenant } from '../api/tenants'
import { AssistantSwitch } from '../components/AssistantSwitch'
import { LoadError } from '../components/LoadError'
import { RenameTenantForm } from '../components/RenameTenantForm'
import { TenantMembers } from '../components/TenantMembers'
import { TenantStatusActions } from '../components/TenantStatusActions'
import { tenantStatus } from '../components/tenantTags'
import { useLoad } from '../components/useLoad'

// api answers 400 for an address that is not an ID, which names no tenant either.
const unknown = (error: unknown) => error instanceof ApiError && (error.status === 404 || error.status === 400)

export function TenantPage() {
  const { tenantId = '' } = useParams()
  const load = useCallback(() => getTenant(tenantId), [tenantId])
  const { loading, data, error, retry, replace } = useLoad(load)
  const navigate = useNavigate()

  return (
    <div>
      <Link to="/tenants">All tenants</Link>
      {loading && <Spin className="page-spin" />}
      {unknown(error) ? (
        <Alert type="warning" showIcon title="Tenant not found." />
      ) : (
        error !== undefined && (
          <LoadError
            error={error}
            forbidden="You are not allowed to see tenants."
            failed="The tenant could not be loaded."
            onRetry={retry}
          />
        )
      )}
      {data && (
        // keyed, so that nothing typed or shown for one tenant stays for another
        <div key={data.tenant.id}>
          <Typography.Title level={1}>{data.tenant.name}</Typography.Title>
          <Descriptions
            column={1}
            items={[
              { key: 'status', label: 'Status', children: tenantStatus(data.tenant.status) },
              { key: 'admins', label: 'Tenant admins', children: data.tenant.tenant_admin_count },
              { key: 'members', label: 'Members', children: data.tenant.member_count },
              { key: 'created', label: 'Created', children: new Date(data.tenant.created_at).toLocaleDateString() },
              {
                key: 'assistant',
                label: 'AI assistant',
                children: (
                  <AssistantSwitch
                    tenantId={data.tenant.id}
                    enabled={data.assistant_enabled}
                    onSwitched={(assistant_enabled) => replace({ ...data, assistant_enabled })}
                  />
                ),
              },
            ]}
          />
          <TenantMembers
            tenantId={data.tenant.id}
            // the counts, read again without taking the page away
            onChanged={() => getTenant(data.tenant.id).then(replace, () => {})}
          />
          <Typography.Title level={2}>Edit</Typography.Title>
          <RenameTenantForm tenant={data.tenant} onSaved={(tenant: Tenant) => replace({ ...data, tenant })} />
          <Typography.Title level={2}>Status</Typography.Title>
          <TenantStatusActions
            tenant={data.tenant}
            onChanged={(tenant) => replace({ ...data, tenant })}
            onDeleted={() => navigate('/tenants')}
          />
        </div>
      )}
    </div>
  )
}
