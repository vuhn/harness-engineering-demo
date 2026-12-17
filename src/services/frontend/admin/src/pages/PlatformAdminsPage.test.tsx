import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from '../App'

beforeEach(() => sessionStorage.setItem('knowledge-hub.access-token', 't1'))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const user = (id: string, username: string, extra: object = {}) => ({
  id,
  username,
  display_name: username.toUpperCase(),
  status: 'active',
  platform_admin: true,
  created_at: '2026-12-14T00:00:00Z',
  ...extra,
})

const json = (body: object, status = 200) => new Response(JSON.stringify(body), { status })
const users = (...list: object[]) => json({ users: list, next_page_token: '' })

const admins = 'GET /v1/platform/users?platform_admin=true'

const serve = (answers: Record<string, () => Response>) => {
  const all: Record<string, () => Response> = {
    'GET /v1/platform/users': () => users(user('u2', 'bob', { platform_admin: false })),
    ...answers,
  }
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (url, init) => all[`${init?.method} ${url as string}`]())
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const open = () =>
  render(
    <MemoryRouter initialEntries={['/admins']}>
      <App />
    </MemoryRouter>,
  )

const changes = (fetchMock: ReturnType<typeof serve>) =>
  fetchMock.mock.calls.filter(([, init]) => init?.method !== 'GET').map(([url, init]) => `${init?.method} ${url as string}`)

const pickBob = async () => {
  fireEvent.mouseDown(screen.getByRole('combobox', { name: 'User' }))
  fireEvent.click(await screen.findByText('BOB (bob)'))
  fireEvent.click(screen.getByRole('button', { name: 'Make platform admin' }))
}

test('lists the platform admins with their status', async () => {
  serve({ [admins]: () => users(user('u1', 'ann'), user('u3', 'cat', { status: 'deactivated' })) })
  open()
  await screen.findByText('ANN')
  expect(screen.getByRole('row', { name: /ann ANN Active/ })).toBeTruthy()
  expect(screen.getByRole('row', { name: /cat CAT Deactivated/ })).toBeTruthy()
})

test('grants the role to a picked user and reads the list again', async () => {
  let granted = false
  const fetchMock = serve({
    [admins]: () => (granted ? users(user('u1', 'ann'), user('u2', 'bob')) : users(user('u1', 'ann'))),
    'PUT /v1/platform/admins/u2': () => {
      granted = true
      return json({ user: user('u2', 'bob') })
    },
  })
  open()
  await screen.findByText('ANN')
  await pickBob()

  await screen.findByRole('link', { name: 'bob' })
  expect(screen.getByRole('row', { name: /bob BOB Active/ })).toBeTruthy()
  expect(changes(fetchMock)).toEqual(['PUT /v1/platform/admins/u2'])
})

test('a refused grant says why', async () => {
  serve({
    [admins]: () => users(user('u1', 'ann')),
    'PUT /v1/platform/admins/u2': () => json({ message: 'user is deactivated' }, 400),
  })
  open()
  await screen.findByText('ANN')
  await pickBob()

  expect(await screen.findByText('user is deactivated')).toBeTruthy()
})

test('revoking asks first, then reads the list again', async () => {
  let revoked = false
  const fetchMock = serve({
    [admins]: () => (revoked ? users(user('u1', 'ann')) : users(user('u1', 'ann'), user('u2', 'bob'))),
    'DELETE /v1/platform/admins/u2': () => {
      revoked = true
      return json({ user: user('u2', 'bob', { platform_admin: false }) })
    },
  })
  open()
  fireEvent.click(await screen.findByRole('button', { name: 'Revoke bob' }))
  expect(changes(fetchMock)).toEqual([])
  fireEvent.click(screen.getByRole('button', { name: 'Revoke' }))

  await vi.waitFor(() => expect(screen.queryByRole('row', { name: /bob BOB/ })).toBeNull())
  expect(changes(fetchMock)).toEqual(['DELETE /v1/platform/admins/u2'])
})

test('the last admin stays and the message is shown', async () => {
  serve({
    [admins]: () => users(user('u1', 'ann')),
    'DELETE /v1/platform/admins/u1': () => json({ message: 'at least one active platform admin is needed' }, 409),
  })
  open()
  fireEvent.click(await screen.findByRole('button', { name: 'Revoke ann' }))
  fireEvent.click(screen.getByRole('button', { name: 'Revoke' }))

  expect(await screen.findByText('at least one active platform admin is needed')).toBeTruthy()
  expect(screen.getByRole('row', { name: /ann ANN/ })).toBeTruthy()
})

test('after revoking oneself the page says not allowed and offers no change', async () => {
  let revoked = false
  serve({
    [admins]: () => (revoked ? json({ message: 'permission denied' }, 403) : users(user('u1', 'ann'))),
    'DELETE /v1/platform/admins/u1': () => {
      revoked = true
      return json({ user: user('u1', 'ann', { platform_admin: false }) })
    },
  })
  open()
  fireEvent.click(await screen.findByRole('button', { name: 'Revoke ann' }))
  fireEvent.click(screen.getByRole('button', { name: 'Revoke' }))

  expect(await screen.findByText('You are not allowed to see platform admins.')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Make platform admin' })).toBeNull()
})

test('walks the pages, and reads from the first one again after a change', async () => {
  const page = (next: string, ...list: object[]) => json({ users: list, next_page_token: next })
  const fetchMock = serve({
    [admins]: () => page('n2', user('u1', 'ann')),
    'GET /v1/platform/users?platform_admin=true&page_token=n2': () => page('', user('u3', 'cat')),
    'DELETE /v1/platform/admins/u3': () => json({ user: user('u3', 'cat', { platform_admin: false }) }),
  })
  open()
  await screen.findByText('ANN')
  fireEvent.click(screen.getByRole('button', { name: 'Next page' }))
  await screen.findByText('CAT')
  fireEvent.click(screen.getByRole('button', { name: 'Revoke cat' }))
  fireEvent.click(screen.getByRole('button', { name: 'Revoke' }))

  await screen.findByText('ANN')
  expect((screen.getByRole('button', { name: 'Previous page' }) as HTMLButtonElement).disabled).toBe(true)
  expect(fetchMock.mock.calls.at(-1)?.[0]).toBe('/v1/platform/users?platform_admin=true')
})
