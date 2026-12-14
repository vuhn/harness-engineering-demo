import { useSyncExternalStore } from 'react'

// The token lives in sessionStorage: it survives a reload and ends with the tab
// (docs/harness/decisions.md).
const key = 'knowledge-hub.access-token'
const listeners = new Set<() => void>()

const changed = () => listeners.forEach((listener) => listener())

const subscribe = (listener: () => void) => {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export const getToken = () => sessionStorage.getItem(key)

export function setToken(token: string) {
  sessionStorage.setItem(key, token)
  changed()
}

export function clearToken() {
  sessionStorage.removeItem(key)
  changed()
}

/** The kept token, re-rendering the caller when it changes. */
export const useToken = () => useSyncExternalStore(subscribe, getToken)
