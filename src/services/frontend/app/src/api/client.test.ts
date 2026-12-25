import { afterEach, expect, test, vi } from 'vitest'
import { request } from './client'
import { getToken, setToken } from './session'

afterEach(() => {
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const answer = (status: number, body: string) => {
  const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(new Response(body, { status }))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

test('sends the token and the JSON body', async () => {
  setToken('t1')
  const fetchMock = answer(200, '{"ok":true}')
  await expect(request('POST', '/v1/x', { a: 1 })).resolves.toEqual({ ok: true })
  expect(fetchMock).toHaveBeenCalledWith('/v1/x', {
    method: 'POST',
    headers: { Authorization: 'Bearer t1', 'Content-Type': 'application/json' },
    body: '{"a":1}',
  })
})

test('sends no token when none is kept', async () => {
  const fetchMock = answer(200, '{}')
  await request('GET', '/v1/x')
  expect(fetchMock).toHaveBeenCalledWith('/v1/x', { method: 'GET', headers: {}, body: undefined })
})

test('turns an error answer into its status and message', async () => {
  answer(409, '{"message":"username taken"}')
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ status: 409, message: 'username taken' })
})

test('reads the error code from the ErrorInfo detail', async () => {
  const info = '{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"invalid_credentials","domain":"api"}'
  answer(401, `{"message":"no","details":[{"@type":"other","reason":"x"},${info}]}`)
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ code: 'invalid_credentials' })
  answer(400, '{"message":"no","details":[]}')
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ code: '' })
  answer(502, '<html>bad gateway</html>')
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ code: '' })
})

test('gives a readable message for a server error or an answer that is not JSON', async () => {
  const unavailable = 'The server is unavailable. Try again in a moment.'
  answer(503, '{"message":"Service Unavailable"}')
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ status: 503, message: unavailable })
  answer(502, '<html>bad gateway</html>')
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ status: 502, message: unavailable })
})

test('says so when the server cannot be reached', async () => {
  vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockRejectedValue(new TypeError('failed')))
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ status: 0 })
})

test('a 401 drops the token that was sent', async () => {
  setToken('t1')
  answer(401, '{"message":"unauthenticated"}')
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ status: 401 })
  expect(getToken()).toBeNull()
})

test('a late 401 keeps the token of a newer sign-in', async () => {
  setToken('old')
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>().mockImplementation(async () => {
      setToken('new')
      return new Response('{}', { status: 401 })
    }),
  )
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ status: 401 })
  expect(getToken()).toBe('new')
})

test('a 403 keeps the token', async () => {
  setToken('t1')
  answer(403, '{"message":"permission denied"}')
  await expect(request('GET', '/v1/x')).rejects.toMatchObject({ status: 403 })
  expect(getToken()).toBe('t1')
})
