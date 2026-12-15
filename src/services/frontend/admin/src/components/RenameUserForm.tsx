import { Alert, Button, Form, Input } from 'antd'
import { useState } from 'react'
import { ApiError } from '../api/client'
import { editUser, type User } from '../api/users'
import { characters } from './userRules'

interface Props {
  user: User
  onSaved: (user: User) => void
}

const explain = (error: unknown) => {
  if (!(error instanceof ApiError)) return 'The display name could not be saved.'
  if (error.status === 403) return 'You are not allowed to change users.'
  return error.message
}

/** Changes the display name, the one thing about a user that can be edited. */
export function RenameUserForm({ user, onSaved }: Props) {
  const [result, setResult] = useState<{ type: 'success' | 'error'; title: string }>()
  const [busy, setBusy] = useState(false)

  const submit = async ({ display_name }: { display_name: string }) => {
    setBusy(true)
    setResult(undefined)
    try {
      onSaved((await editUser(user.id, display_name)).user)
      setResult({ type: 'success', title: 'Display name saved.' })
    } catch (e) {
      setResult({ type: 'error', title: explain(e) })
    }
    setBusy(false)
  }

  return (
    <div className="narrow-form">
      {result && <Alert type={result.type} showIcon title={result.title} className="form-alert" />}
      <Form
        layout="vertical"
        requiredMark={false}
        initialValues={{ display_name: user.display_name }}
        onFinish={submit}
        disabled={busy}
      >
        <Form.Item name="display_name" label="Display name" rules={[characters('Display name', 1, 200)]}>
          <Input autoComplete="off" />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={busy}>
          Save name
        </Button>
      </Form>
    </div>
  )
}
