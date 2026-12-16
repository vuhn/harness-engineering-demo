import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from '../App'

beforeEach(() => sessionStorage.setItem('knowledge-hub.access-token', 't1'))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const tenant = (extra: object = {}) => ({
  id: 't1',
  name: 'Acme',
  status: 'active',
  tenant_admin_count: 1,
  member_count: 5,
  created_at: '2026-12-14T00:00:00Z',
  ...extra,
})

const json = (body: object, status = 200) => new Response(JSON.stringify(body), { status })

// Answers "METHOD address"; anything else on the members of the tenant is empty.
const serve = (answers: Record<string, () => Response> = {}) => {
  const all: Record<string, () => Response> = {
    'GET /v1/platform/tenants/t1': () => json({ tenant: tenant(), assistant_enabled: false }),
    'GET /v1/platform/tenants/t1/members': () => json({ members: [], next_page_token: '' }),
    'GET /v1/platform/tenants': () => json({ tenants: [], next_page_token: '' }),
    ...answers,
  }
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (url, init) => all[`${init?.method} ${url as string}`]())
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const open = () =>
  render(
    <MemoryRouter initialEntries={['/tenants/t1']}>
      <App />
    </MemoryRouter>,
  )

const button = (name: string) => screen.getByRole('button', { name }) as HTMLButtonElement
const heading = (name: string) => screen.findByRole('heading', { level: 1, name })
const assistant = () => screen.getByRole('switch', { name: 'AI assistant' })
const sent = (fetchMock: ReturnType<typeof serve>, method: string) =>
  fetchMock.mock.calls.filter(([, init]) => init?.method === method).map(([url, init]) => `${url as string} ${init?.body}`)

test('shows the tenant', async () => {
  serve()
  open()
  expect(await heading('Acme')).toBeTruthy()
  expect(screen.getByText('Active')).toBeTruthy()
  expect(assistant().getAttribute('aria-checked')).toBe('false')
})

test.each([404, 400])('an unknown tenant (%i) is not found', async (status) => {
  serve({ 'GET /v1/platform/tenants/t1': () => json({}, status) })
  open()
  expect(await screen.findByText('Tenant not found.')).toBeTruthy()
})

test('who may not see tenants is told so, with no action', async () => {
  serve({ 'GET /v1/platform/tenants/t1': () => json({}, 403) })
  open()
  expect(await screen.findByText('You are not allowed to see tenants.')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'Delete tenant' })).toBeNull()
})

test('renames the tenant', async () => {
  const fetchMock = serve({ 'PATCH /v1/platform/tenants/t1': () => json({ tenant: tenant({ name: 'Apex' }) }) })
  open()
  await heading('Acme')
  fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Apex' } })
  fireEvent.click(button('Save name'))
  expect(await heading('Apex')).toBeTruthy()
  expect(sent(fetchMock, 'PATCH')).toEqual(['/v1/platform/tenants/t1 {"name":"Apex"}'])
})

test('switches the assistant, and keeps it when refused', async () => {
  let refuse = false
  const fetchMock = serve({
    'PUT /v1/platform/tenants/t1/assistant': () => (refuse ? json({ message: 'not found' }, 404) : json({ tenant: tenant() })),
  })
  open()
  await heading('Acme')
  fireEvent.click(assistant())
  await waitFor(() => expect(assistant().getAttribute('aria-checked')).toBe('true'))
  refuse = true
  fireEvent.click(assistant())
  expect(await screen.findByText('not found')).toBeTruthy()
  expect(assistant().getAttribute('aria-checked')).toBe('true')
  expect(sent(fetchMock, 'PUT')).toEqual([
    '/v1/platform/tenants/t1/assistant {"enabled":true}',
    '/v1/platform/tenants/t1/assistant {"enabled":false}',
  ])
})

test('suspends after a confirmation, then reactivates', async () => {
  const fetchMock = serve({
    'POST /v1/platform/tenants/t1:suspend': () => json({ tenant: tenant({ status: 'suspended' }) }),
    'POST /v1/platform/tenants/t1:reactivate': () => json({ tenant: tenant() }),
  })
  open()
  await heading('Acme')
  fireEvent.click(button('Suspend tenant'))
  expect(sent(fetchMock, 'POST')).toEqual([])
  fireEvent.click(button('Suspend'))
  expect(await screen.findByText('Suspended')).toBeTruthy()
  fireEvent.click(button('Reactivate tenant'))
  expect(await screen.findByText('Active')).toBeTruthy()
  expect(sent(fetchMock, 'POST')).toEqual(['/v1/platform/tenants/t1:suspend {}', '/v1/platform/tenants/t1:reactivate {}'])
})

test('deletes only after the name is typed, and returns to the list', async () => {
  const fetchMock = serve({ 'POST /v1/platform/tenants/t1:delete': () => json({}) })
  open()
  await heading('Acme')
  fireEvent.click(button('Delete tenant'))
  const name = screen.getByRole('textbox', { name: 'Tenant name' })
  fireEvent.change(name, { target: { value: 'acme' } })
  expect(button('Delete').disabled).toBe(true)
  fireEvent.change(name, { target: { value: 'Acme' } })
  fireEvent.click(button('Delete'))
  expect(await heading('Tenants')).toBeTruthy()
  expect(sent(fetchMock, 'POST')).toEqual(['/v1/platform/tenants/t1:delete {"confirm_name":"Acme"}'])
})

test('a refused delete keeps the dialog with the message', async () => {
  serve({ 'POST /v1/platform/tenants/t1:delete': () => json({ message: 'the name does not match the tenant' }, 400) })
  open()
  await heading('Acme')
  fireEvent.click(button('Delete tenant'))
  fireEvent.change(screen.getByRole('textbox', { name: 'Tenant name' }), { target: { value: 'Acme' } })
  fireEvent.click(button('Delete'))
  expect(await screen.findByText('the name does not match the tenant')).toBeTruthy()
  expect(screen.getByRole('dialog')).toBeTruthy()
})

const member = (name: string, role = 'member') => ({
  user_id: `id-${name}`,
  username: name,
  display_name: name,
  user_status: 'active',
  role,
})

const members = (list: object[], next = '') => () => json({ members: list, next_page_token: next })

const row = (name: RegExp) => screen.findByRole('row', { name })

const pick = async (combobox: string, option: string) => {
  fireEvent.mouseDown(screen.getByRole('combobox', { name: combobox }))
  // the option in the list: a select that already shows it has the title too
  fireEvent.click(
    await waitFor(() => {
      const found = document.querySelector(`.ant-select-item-option[title="${option}"]`)
      if (!found) throw new Error(`no option ${option}`)
      return found
    }),
  )
}

const userSearch = () => json({ users: [{ id: 'id-ben', username: 'ben', display_name: 'ben', status: 'active' }], next_page_token: '' })

test('lists the members with their role, a custom one included, and walks the pages', async () => {
  serve({
    'GET /v1/platform/tenants/t1/members': members([member('ann', 'tenant_admin'), member('cat', 'custom')], 'n1'),
    'GET /v1/platform/tenants/t1/members?page_token=n1': members([member('dan')]),
  })
  open()
  expect((await row(/ann/)).textContent).toContain('Tenant admin')
  expect((await row(/cat/)).textContent).toContain('Custom role')
  fireEvent.click(button('Next page'))
  expect(await row(/dan/)).toBeTruthy()
})

test('adds a member and reads the counts again', async () => {
  let added = false
  const fetchMock = serve({
    'GET /v1/platform/tenants/t1': () => json({ tenant: tenant(added ? { member_count: 6 } : {}), assistant_enabled: false }),
    'GET /v1/platform/tenants/t1/members': () => members(added ? [member('ben')] : [])(),
    'GET /v1/platform/users': userSearch,
    'POST /v1/platform/tenants/t1/members': () => {
      added = true
      return json({ member: member('ben') })
    },
  })
  open()
  await heading('Acme')
  await pick('User', 'ben (ben)')
  fireEvent.click(button('Add member'))
  expect(await row(/ben/)).toBeTruthy()
  expect(await screen.findByText('6')).toBeTruthy()
  expect(sent(fetchMock, 'POST')).toEqual(['/v1/platform/tenants/t1/members {"user_id":"id-ben","role":"member"}'])
})

test('says that a user is already a member', async () => {
  serve({
    'GET /v1/platform/users': userSearch,
    'POST /v1/platform/tenants/t1/members': () => json({ message: 'the user is already a member' }, 409),
  })
  open()
  await heading('Acme')
  await pick('User', 'ben (ben)')
  fireEvent.click(button('Add member'))
  expect(await screen.findByText('the user is already a member')).toBeTruthy()
})

test('changes a role, offering only the built-in ones', async () => {
  const fetchMock = serve({
    'GET /v1/platform/tenants/t1/members': members([member('cat', 'custom')]),
    'PATCH /v1/platform/tenants/t1/members/id-cat': () => json({ member: member('cat', 'member') }),
  })
  open()
  await row(/cat/)
  fireEvent.mouseDown(screen.getByRole('combobox', { name: 'Role of cat' }))
  await waitFor(() => expect(document.querySelectorAll('.ant-select-item-option')).toHaveLength(2))
  await pick('Role of cat', 'Member')
  await waitFor(() => expect(screen.getByRole('row', { name: /cat/ }).textContent).not.toContain('Custom role'))
  expect(sent(fetchMock, 'PATCH')).toEqual(['/v1/platform/tenants/t1/members/id-cat {"role":"member"}'])
})

const lastAdmin = () => json({ message: 'a tenant needs at least one active tenant admin' }, 409)

test('a refused role change shows why and keeps the role', async () => {
  serve({
    'GET /v1/platform/tenants/t1/members': members([member('ann', 'tenant_admin')]),
    'PATCH /v1/platform/tenants/t1/members/id-ann': lastAdmin,
  })
  open()
  await row(/ann/)
  await pick('Role of ann', 'Member')
  expect(await screen.findByText('a tenant needs at least one active tenant admin')).toBeTruthy()
  expect(screen.getByRole('row', { name: /ann/ }).textContent).toContain('Tenant admin')
})

test('removes a member only after a confirmation', async () => {
  let removed = false
  const fetchMock = serve({
    'GET /v1/platform/tenants/t1/members': () => members(removed ? [] : [member('cat')])(),
    'DELETE /v1/platform/tenants/t1/members/id-cat': () => {
      removed = true
      return json({})
    },
  })
  open()
  await row(/cat/)
  fireEvent.click(button('Remove cat'))
  expect(sent(fetchMock, 'DELETE')).toEqual([])
  fireEvent.click(button('Remove'))
  expect(await screen.findByText('No members.')).toBeTruthy()
  expect(sent(fetchMock, 'DELETE')).toHaveLength(1)
})

test('a refused removal shows why and keeps the member', async () => {
  serve({
    'GET /v1/platform/tenants/t1/members': members([member('ann', 'tenant_admin')]),
    'DELETE /v1/platform/tenants/t1/members/id-ann': lastAdmin,
  })
  open()
  await row(/ann/)
  fireEvent.click(button('Remove ann'))
  fireEvent.click(button('Remove'))
  expect(await screen.findByText('a tenant needs at least one active tenant admin')).toBeTruthy()
  expect(screen.getByRole('row', { name: /ann/ })).toBeTruthy()
})
