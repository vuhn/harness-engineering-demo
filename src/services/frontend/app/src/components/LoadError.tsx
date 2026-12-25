import { Alert, Button } from 'antd'
import { ApiError } from '../api/client'

interface Props {
  error: unknown
  /** Shown when the error says nothing of its own. */
  failed: string
  onRetry: () => void
}

/** A read that failed, with a way to try again. */
export function LoadError({ error, failed, onRetry }: Props) {
  return (
    <Alert
      type="error"
      showIcon
      title={error instanceof ApiError ? error.message : failed}
      action={<Button onClick={onRetry}>Try again</Button>}
    />
  )
}
