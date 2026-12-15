import { Alert, Form, Input, Modal } from 'antd'
import { useState } from 'react'
import { ApiError } from '../api/client'
import { createUser, type NewUser } from '../api/users'
import { characters } from './userRules'

const explain = (error: unknown) => {
  if (!(error instanceof ApiError)) return 'The user could not be created.'
  if (error.status === 403) return 'You are not allowed to create users.'
  return error.message
}

interface Props {
  onClose: () => void
  onCreated: (userId: string) => void
}

/** The form for a new user. A refusal keeps what was typed. */
export function CreateUserDialog({ onClose, onCreated }: Props) {
  const [form] = Form.useForm<NewUser>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (values: NewUser) => {
    setBusy(true)
    setError('')
    try {
      const { user } = await createUser(values)
      onCreated(user.id)
    } catch (e) {
      setError(explain(e))
      setBusy(false)
    }
  }

  // While the request runs the dialog stays, so that its answer is not lost.
  return (
    <Modal
      open
      title="New user"
      okText="Create user"
      onOk={() => form.submit()}
      onCancel={onClose}
      confirmLoading={busy}
      cancelButtonProps={{ disabled: busy }}
      closable={!busy}
      keyboard={!busy}
      mask={{ closable: false }}
    >
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      <Form<NewUser> form={form} layout="vertical" requiredMark={false} onFinish={submit} disabled={busy}>
        <Form.Item name="username" label="Username" rules={[characters('Username', 3, 64)]}>
          <Input autoComplete="off" />
        </Form.Item>
        <Form.Item name="display_name" label="Display name" rules={[characters('Display name', 1, 200)]}>
          <Input autoComplete="off" />
        </Form.Item>
        <Form.Item name="password" label="Initial password" rules={[characters('Password', 12, 128)]}>
          <Input.Password autoComplete="new-password" />
        </Form.Item>
        {/* Lets Enter in a field submit the form. */}
        <button type="submit" hidden>
          Create user
        </button>
      </Form>
    </Modal>
  )
}
