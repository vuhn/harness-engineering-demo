import { request } from './client'
import { setToken } from './session'

/** Signs in and keeps the token. */
export async function signIn(username: string, password: string) {
  const { access_token } = await request<{ access_token: string }>('POST', '/v1/auth/login', { username, password })
  setToken(access_token)
}
