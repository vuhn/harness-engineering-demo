import { Alert, Button, Space } from 'antd'
import { useState } from 'react'
import { deleteTenant, reactivateTenant, suspendTenant, type Tenant } from '../api/tenants'
import { ConfirmDialog } from './ConfirmDialog'
import { explain } from './explain'

interface Props {
  tenant: Tenant
  onChanged: (tenant: Tenant) => void
  onDeleted: () => void
}

/** Suspends, reactivates and deletes the tenant. Suspend and delete ask first. */
export function TenantStatusActions({ tenant, onChanged, onDeleted }: Props) {
  const [asking, setAsking] = useState<'suspend' | 'delete'>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const suspend = async () => {
    try {
      onChanged((await suspendTenant(tenant.id)).tenant)
      return ''
    } catch (e) {
      return explain(e, 'You are not allowed to suspend tenants.', 'The tenant could not be suspended.')
    }
  }
  const reactivate = async () => {
    setBusy(true)
    setError('')
    try {
      onChanged((await reactivateTenant(tenant.id)).tenant)
    } catch (e) {
      setError(explain(e, 'You are not allowed to reactivate tenants.', 'The tenant could not be reactivated.'))
    }
    setBusy(false)
  }
  const remove = async (confirmName: string) => {
    try {
      await deleteTenant(tenant.id, confirmName)
      onDeleted()
      return ''
    } catch (e) {
      return explain(e, 'You are not allowed to delete tenants.', 'The tenant could not be deleted.')
    }
  }

  return (
    <>
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      <Space>
        {tenant.status === 'active' ? (
          <Button onClick={() => setAsking('suspend')}>Suspend tenant</Button>
        ) : (
          <Button onClick={reactivate} loading={busy}>
            Reactivate tenant
          </Button>
        )}
        <Button danger onClick={() => setAsking('delete')}>
          Delete tenant
        </Button>
      </Space>
      {asking === 'suspend' && (
        <ConfirmDialog title="Suspend this tenant?" okText="Suspend" onConfirm={suspend} onClose={() => setAsking(undefined)}>
          <p>Its members lose access until it is reactivated. No data is lost.</p>
        </ConfirmDialog>
      )}
      {asking === 'delete' && (
        <ConfirmDialog
          title="Delete this tenant?"
          okText="Delete"
          typed={{ label: 'Tenant name', value: tenant.name }}
          onConfirm={remove}
          onClose={() => setAsking(undefined)}
        >
          <p>
            This cannot be undone. Type <strong>{tenant.name}</strong> to delete it.
          </p>
        </ConfirmDialog>
      )}
    </>
  )
}
