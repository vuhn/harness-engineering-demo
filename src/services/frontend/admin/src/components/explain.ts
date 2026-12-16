import { ApiError } from '../api/client'

/** What to show for a change that failed: a refusal, the message of api, or failed. */
export const explain = (error: unknown, forbidden: string, failed: string) => {
  if (!(error instanceof ApiError)) return failed
  return error.status === 403 ? forbidden : error.message
}
