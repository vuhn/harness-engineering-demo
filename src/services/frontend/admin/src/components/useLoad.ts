import { useEffect, useState } from 'react'

interface Answer<T> {
  /** The request this answers, so that a late answer is never shown for another. */
  load: () => Promise<T>
  attempt: number
  data?: T
  error?: unknown
}

/**
 * Runs load, and again when it changes or retry is called. Give it a function
 * that is stable between renders (useCallback).
 */
export function useLoad<T>(load: () => Promise<T>) {
  const [attempt, setAttempt] = useState(0)
  const [answer, setAnswer] = useState<Answer<T>>()

  useEffect(() => {
    let current = true
    load().then(
      (data) => current && setAnswer({ load, attempt, data }),
      (error: unknown) => current && setAnswer({ load, attempt, error }),
    )
    return () => {
      current = false
    }
  }, [load, attempt])

  const loading = answer?.load !== load || answer.attempt !== attempt
  return {
    loading,
    data: loading ? undefined : answer.data,
    error: loading ? undefined : answer.error,
    retry: () => setAttempt(attempt + 1),
    /** Shows data that a change answered with, without loading again. */
    replace: (data: T) => setAnswer({ load, attempt, data }),
  }
}
