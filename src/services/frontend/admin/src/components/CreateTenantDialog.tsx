import { Alert, Form, Input, Modal } from 'antd'
import { useState } from 'react'
import { createTenant } from '../api/tenants'
import { explain } from './explain'
import { characters } from './userRules'
import { UserPicker } from './UserPicker'

interface Values {
  name: string
  admin_user_id: string
}

interface Props {
  onClose: () => void
  onCreated: () => void
}

/** The form for a new tenant and its first admin. A refusal keeps what was typed. */
export function CreateTenantDialog({ onClose, onCreated }: Props) {
  const [form] = Form.useForm<Values>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async ({ name, admin_user_id }: Values) => {
    setBusy(true)
    setError('')
    try {
      await createTenant(name, admin_user_id)
      onCreated()
    } catch (e) {
      setError(explain(e, 'You are not allowed to create tenants.', 'The tenant could not be created.'))
      setBusy(false)
    }
  }

  // While the request runs the dialog stays, so that its answer is not lost.
  return (
    <Modal
      open
      title="New tenant"
      okText="Create tenant"
      onOk={() => form.submit()}
      onCancel={onClose}
      confirmLoading={busy}
      cancelButtonProps={{ disabled: busy }}
      closable={!busy}
      keyboard={!busy}
      mask={{ closable: false }}
    >
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      <Form<Values> form={form} layout="vertical" requiredMark={false} onFinish={submit} disabled={busy}>
        <Form.Item name="name" label="Name" rules={[characters('Name', 1, 200)]}>
          <Input autoComplete="off" />
        </Form.Item>
        <Form.Item name="admin_user_id" label="First admin" rules={[{ required: true, message: 'Pick the first admin.' }]}>
          <UserPicker />
        </Form.Item>
      </Form>
    </Modal>
  )
}
