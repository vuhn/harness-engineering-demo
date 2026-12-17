import { Alert, Button, Form } from 'antd'
import { useState } from 'react'
import { grantPlatformAdmin } from '../api/users'
import { explain } from './explain'
import { UserPicker } from './UserPicker'

interface Values {
  user_id: string
}

/** Makes an existing user a platform admin. A refusal keeps who was picked. */
export function GrantAdminForm({ onGranted }: { onGranted: () => void }) {
  const [form] = Form.useForm<Values>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async ({ user_id }: Values) => {
    setBusy(true)
    setError('')
    try {
      await grantPlatformAdmin(user_id)
      form.resetFields()
      onGranted()
    } catch (e) {
      setError(explain(e, 'You are not allowed to grant the role.', 'The role could not be granted.'))
    }
    setBusy(false)
  }

  return (
    <div className="narrow-form">
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      <Form<Values> form={form} layout="vertical" requiredMark={false} onFinish={submit} disabled={busy}>
        <Form.Item name="user_id" label="User" rules={[{ required: true, message: 'Pick a user.' }]}>
          <UserPicker />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={busy}>
          Make platform admin
        </Button>
      </Form>
    </div>
  )
}
