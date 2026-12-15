import { Alert, Button } from 'antd'
import { ApiError } from '../api/client'

interface Props {
  error: unknown
  /** What a caller without the permission is told. */
  forbidden: string
  /** Shown when the error says nothing of its own. */
  failed: string
  onRetry: () => void
}

/** A read that failed: a refusal, or a message with a way to try again. */
export function LoadError({ error, forbidden, failed, onRetry }: Props) {
  const refused = error instanceof ApiError && error.status === 403
  return (
    <Alert
      type={refused ? 'warning' : 'error'}
      showIcon
      title={refused ? forbidden : error instanceof ApiError ? error.message : failed}
      action={!refused && <Button onClick={onRetry}>Try again</Button>}
    />
  )
}
