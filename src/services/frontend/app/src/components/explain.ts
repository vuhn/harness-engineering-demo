import { ApiError } from '../api/client'

const refusals: Record<string, string> = {
  not_found: 'The folder is no longer there.',
  invalid_move: 'A folder cannot be moved into itself or a folder inside it.',
  tree_too_deep: 'Folders can be nested at most 32 levels deep.',
}

/** What to show for a change that failed. */
export const explain = (error: unknown, forbidden: string, failed: string) => {
  if (!(error instanceof ApiError)) return failed
  if (error.status === 403) return forbidden
  return refusals[error.code] ?? error.message
}
