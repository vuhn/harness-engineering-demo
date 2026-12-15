import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from '../App'
import type { User } from '../api/users'

beforeEach(() => sessionStorage.setItem('knowledge-hub.access-token', 't1'))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const ann: User = {
  id: 'u1',
  username: 'ann',
  display_name: 'Ann Smith',
  status: 'active',
  platform_admin: true,
  created_at: '2026-12-14T00:00:00Z',
}

const answer = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status })

const serve = (handle: (init?: RequestInit) => Response) => {
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (_, init) => handle(init))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const open = (path = '/users/u1') =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  )

const rename = (name: string) => {
  fireEvent.change(screen.getByLabelText('Display name'), { target: { value: name } })
  fireEvent.click(screen.getByRole('button', { name: 'Save name' }))
}

test('shows the user with their tenants and roles', async () => {
  const fetchMock = serve(() =>
    answer({
      user: ann,
      memberships: [
        { tenant_id: 't1', tenant_name: 'Acme', tenant_status: 'active', role: 'tenant_admin' },
        { tenant_id: 't2', tenant_name: 'Globex', tenant_status: 'suspended', role: 'custom' },
      ],
    }),
  )
  open()
  expect(await screen.findByRole('heading', { level: 1, name: 'Ann Smith' })).toBeTruthy()
  expect(screen.getByRole('row', { name: /Acme Active Tenant admin/ })).toBeTruthy()
  expect(screen.getByRole('row', { name: /Globex Suspended Custom role/ })).toBeTruthy()
  expect(screen.getByText('Platform admin', { selector: '.ant-tag' })).toBeTruthy()
  expect(fetchMock.mock.calls[0][0]).toBe('/v1/platform/users/u1')
})

test('renaming sends the new name and shows it', async () => {
  const fetchMock = serve((init) =>
    init?.method === 'PATCH'
      ? answer({ user: { ...ann, display_name: 'Ann Jones' } })
      : answer({ user: ann, memberships: [] }),
  )
  open()
  expect(await screen.findByText('Not a member of any tenant.')).toBeTruthy()
  rename('Ann Jones')

  expect(await screen.findByRole('heading', { level: 1, name: 'Ann Jones' })).toBeTruthy()
  expect(screen.getByText('Display name saved.')).toBeTruthy()
  expect(fetchMock.mock.calls[1]).toMatchObject(['/v1/platform/users/u1', { body: '{"display_name":"Ann Jones"}' }])
})

test('a refused rename says so and keeps the old name', async () => {
  serve((init) =>
    init?.method === 'PATCH' ? answer({ message: 'permission denied' }, 403) : answer({ user: ann, memberships: [] }),
  )
  open()
  await screen.findByRole('heading', { level: 1, name: 'Ann Smith' })
  rename('Mallory')

  expect(await screen.findByText('You are not allowed to change users.')).toBeTruthy()
  expect(screen.getByRole('heading', { level: 1, name: 'Ann Smith' })).toBeTruthy()
})

test.each([404, 400])('an answer of %i says the user is not found', async (status) => {
  serve(() => answer({ message: 'not found' }, status))
  open()
  expect(await screen.findByText('User not found.')).toBeTruthy()
  expect(screen.queryByRole('table')).toBeNull()
})

test('a user who is not a platform admin sees not allowed and no data', async () => {
  serve(() => answer({ message: 'permission denied' }, 403))
  open()
  expect(await screen.findByText('You are not allowed to see users.')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Save name' })).toBeNull()
})
