import { Alert, Button, Form, Select } from 'antd'
import { useState } from 'react'
import { addMember, type BuiltInRole } from '../api/tenants'
import { explain } from './explain'
import { roleOptions } from './roles'
import { UserPicker } from './UserPicker'

interface Values {
  user_id: string
  role: BuiltInRole
}

interface Props {
  tenantId: string
  onAdded: () => void
}

/** Adds an existing user to the tenant. A refusal keeps what was picked. */
export function AddMemberForm({ tenantId, onAdded }: Props) {
  const [form] = Form.useForm<Values>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async ({ user_id, role }: Values) => {
    setBusy(true)
    setError('')
    try {
      await addMember(tenantId, user_id, role)
      form.resetFields()
      onAdded()
    } catch (e) {
      setError(explain(e, 'You are not allowed to add members.', 'The member could not be added.'))
    }
    setBusy(false)
  }

  return (
    <div className="narrow-form">
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      <Form<Values>
        form={form}
        layout="vertical"
        requiredMark={false}
        initialValues={{ role: 'member' }}
        onFinish={submit}
        disabled={busy}
      >
        <Form.Item name="user_id" label="User" rules={[{ required: true, message: 'Pick a user.' }]}>
          <UserPicker />
        </Form.Item>
        <Form.Item name="role" label="Role">
          <Select options={roleOptions} />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={busy}>
          Add member
        </Button>
      </Form>
    </div>
  )
}
