import { Alert, Button, Form, Input, Typography } from 'antd'
import { useState } from 'react'
import { signIn } from '../api/auth'
import { ApiError } from '../api/client'

interface Credentials {
  username: string
  password: string
}

const explain = (error: unknown) => {
  if (!(error instanceof ApiError)) return 'Sign-in failed. Try again.'
  if (error.status === 401) return 'Wrong username or password.'
  if (error.status === 429) return 'Too many attempts. Wait a few minutes, then try again.'
  return error.message
}

export function SignInPage() {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  // On success the kept token moves the app to the home page.
  const submit = async ({ username, password }: Credentials) => {
    setBusy(true)
    setError('')
    try {
      await signIn(username, password)
    } catch (e) {
      setError(explain(e))
      setBusy(false)
    }
  }

  return (
    <main className="sign-in">
      <Typography.Title level={1}>Knowledge Hub admin</Typography.Title>
      {error && <Alert type="error" showIcon title={error} />}
      <Form<Credentials> layout="vertical" requiredMark={false} onFinish={submit}>
        <Form.Item name="username" label="Username" rules={[{ required: true, message: 'Enter your username.' }]}>
          <Input autoComplete="username" maxLength={64} />
        </Form.Item>
        <Form.Item name="password" label="Password" rules={[{ required: true, message: 'Enter your password.' }]}>
          <Input.Password autoComplete="current-password" maxLength={128} />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={busy} disabled={busy} block>
          Sign in
        </Button>
      </Form>
    </main>
  )
}
