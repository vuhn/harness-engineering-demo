import { Alert, Switch } from 'antd'
import { useState } from 'react'
import { setTenantAssistant } from '../api/tenants'
import { explain } from './explain'

interface Props {
  tenantId: string
  enabled: boolean
  onSwitched: (enabled: boolean) => void
}

/** The AI assistant of the tenant. The switch moves only once api has answered. */
export function AssistantSwitch({ tenantId, enabled, onSwitched }: Props) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const change = async (next: boolean) => {
    setBusy(true)
    setError('')
    try {
      await setTenantAssistant(tenantId, next)
      onSwitched(next)
    } catch (e) {
      setError(explain(e, 'You are not allowed to switch the assistant.', 'The assistant could not be switched.'))
    }
    setBusy(false)
  }

  return (
    <>
      <Switch aria-label="AI assistant" checked={enabled} onChange={change} loading={busy} />
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
    </>
  )
}
