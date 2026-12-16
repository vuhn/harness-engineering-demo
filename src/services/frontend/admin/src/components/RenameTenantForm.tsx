import { Alert, Button, Form, Input } from 'antd'
import { useState } from 'react'
import { renameTenant, type Tenant } from '../api/tenants'
import { explain } from './explain'
import { characters } from './userRules'

interface Props {
  tenant: Tenant
  onSaved: (tenant: Tenant) => void
}

export function RenameTenantForm({ tenant, onSaved }: Props) {
  const [result, setResult] = useState<{ type: 'success' | 'error'; title: string }>()
  const [busy, setBusy] = useState(false)

  const submit = async ({ name }: { name: string }) => {
    setBusy(true)
    setResult(undefined)
    try {
      onSaved((await renameTenant(tenant.id, name)).tenant)
      setResult({ type: 'success', title: 'Name saved.' })
    } catch (e) {
      setResult({ type: 'error', title: explain(e, 'You are not allowed to rename tenants.', 'The name could not be saved.') })
    }
    setBusy(false)
  }

  return (
    <div className="narrow-form">
      {result && <Alert type={result.type} showIcon title={result.title} className="form-alert" />}
      <Form layout="vertical" requiredMark={false} initialValues={{ name: tenant.name }} onFinish={submit} disabled={busy}>
        <Form.Item name="name" label="Name" rules={[characters('Name', 1, 200)]}>
          <Input autoComplete="off" />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={busy}>
          Save name
        </Button>
      </Form>
    </div>
  )
}
