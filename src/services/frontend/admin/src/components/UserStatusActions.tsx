import { Alert, Button } from 'antd'
import { useState } from 'react'
import { deactivateUser, reactivateUser, type User } from '../api/users'
import { ConfirmDialog } from './ConfirmDialog'
import { explain } from './explain'

interface Props {
  user: User
  onChanged: (user: User) => void
}

/** Deactivates or reactivates the user. Deactivation asks first. */
export function UserStatusActions({ user, onChanged }: Props) {
  const [asking, setAsking] = useState(false)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const deactivate = async () => {
    try {
      onChanged((await deactivateUser(user.id)).user)
      return ''
    } catch (e) {
      return explain(e, 'You are not allowed to deactivate users.', 'The user could not be deactivated.')
    }
  }
  const reactivate = async () => {
    setBusy(true)
    setError('')
    try {
      onChanged((await reactivateUser(user.id)).user)
    } catch (e) {
      setError(explain(e, 'You are not allowed to reactivate users.', 'The user could not be reactivated.'))
    }
    setBusy(false)
  }

  return (
    <>
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      {user.status === 'active' ? (
        <Button key="deactivate" danger onClick={() => setAsking(true)}>
          Deactivate user
        </Button>
      ) : (
        <Button key="reactivate" onClick={reactivate} loading={busy}>
          Reactivate user
        </Button>
      )}
      {asking && (
        <ConfirmDialog
          title={`Deactivate ${user.username}?`}
          okText="Deactivate"
          onConfirm={deactivate}
          onClose={() => setAsking(false)}
        >
          <p>They are denied everything until reactivated, and cannot sign in. No data is lost.</p>
        </ConfirmDialog>
      )}
    </>
  )
}
