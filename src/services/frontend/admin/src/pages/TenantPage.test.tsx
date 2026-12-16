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
