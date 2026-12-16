import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from '../App'
import { getToken } from '../api/session'
import type { Tenant } from '../api/tenants'

beforeEach(() => sessionStorage.setItem('knowledge-hub.access-token', 't1'))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const tenant = (name: string, status: Tenant['status'] = 'active'): Tenant => ({
  id: name,
  name,
  status,
  tenant_admin_count: 1,
  member_count: 5,
  created_at: '2026-12-14T00:00:00Z',
})

const page = (tenants: Tenant[], next = '') => new Response(JSON.stringify({ tenants, next_page_token: next }))

// Answers by address; a new Response for each call, since a body is read once.
const serve = (answers: Record<string, () => Response>) => {
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (url) => answers[url as string]())
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const open = () =>
  render(
    <MemoryRouter initialEntries={['/tenants']}>
      <App />
    </MemoryRouter>,
  )

const row = (name: RegExp) => screen.findByRole('row', { name })
const button = (name: string) => screen.getByRole('button', { name }) as HTMLButtonElement

test('lists the tenants with their status and counts', async () => {
  const fetchMock = serve({ '/v1/platform/tenants': () => page([tenant('Acme'), tenant('Globex', 'suspended')]) })
  open()
  expect(await row(/Acme Active 1 5/)).toBeTruthy()
  expect(await row(/Globex Suspended/)).toBeTruthy()
  expect(fetchMock.mock.calls[0]).toMatchObject(['/v1/platform/tenants', { headers: { Authorization: 'Bearer t1' } }])
  expect(button('Previous page').disabled).toBe(true)
  expect(button('Next page').disabled).toBe(true)
})

test('walks the pages forward and back', async () => {
  serve({
    '/v1/platform/tenants': () => page([tenant('Acme')], 'n1'),
    '/v1/platform/tenants?page_token=n1': () => page([tenant('Globex')]),
  })
  open()
  await row(/Acme/)
  fireEvent.click(button('Next page'))
  expect(await row(/Globex/)).toBeTruthy()
  expect(screen.queryByRole('row', { name: /Acme/ })).toBeNull()
  fireEvent.click(button('Previous page'))
  expect(await row(/Acme/)).toBeTruthy()
})

test('filtering by status starts at the first page', async () => {
  serve({
    '/v1/platform/tenants': () => page([tenant('Acme')], 'n1'),
    '/v1/platform/tenants?page_token=n1': () => page([tenant('Initech')]),
    '/v1/platform/tenants?status=suspended': () => page([tenant('Globex', 'suspended')]),
  })
  open()
  await row(/Acme/)
  fireEvent.click(button('Next page'))
  await row(/Initech/)
  fireEvent.click(screen.getByRole('radio', { name: 'Suspended' }))
  expect(await row(/Globex/)).toBeTruthy()
  expect(button('Previous page').disabled).toBe(true)
})

test('says so when there is no tenant', async () => {
  serve({ '/v1/platform/tenants': () => page([]) })
  open()
  expect(await screen.findByText('No tenants.')).toBeTruthy()
})

test('a user who is not a platform admin sees not allowed and no rows', async () => {
  serve({ '/v1/platform/tenants': () => new Response('{"message":"permission denied"}', { status: 403 }) })
  open()
  expect(await screen.findByText('You are not allowed to see tenants.')).toBeTruthy()
  expect(screen.queryByRole('table')).toBeNull()
  expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull()
  expect(getToken()).toBe('t1')
})

test('a failure shows the message and can be tried again', async () => {
  let calls = 0
  serve({
    '/v1/platform/tenants': () => (calls++ === 0 ? new Response('{}', { status: 503 }) : page([tenant('Acme')])),
  })
  open()
  expect(await screen.findByText('The server is unavailable. Try again in a moment.')).toBeTruthy()
  fireEvent.click(button('Try again'))
  expect(await row(/Acme/)).toBeTruthy()
})

test('a refused token returns to sign-in', async () => {
  serve({ '/v1/platform/tenants': () => new Response('{}', { status: 401 }) })
  open()
  expect(await screen.findByRole('button', { name: 'Sign in' })).toBeTruthy()
  expect(getToken()).toBeNull()
})

test('shows a spinner, and not the empty message, until the answer comes', async () => {
  let respond: (response: Response) => void = () => {}
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>().mockReturnValue(
      new Promise((resolve) => {
        respond = resolve
      }),
    ),
  )
  open()
  const spinner = () => document.querySelector('.ant-spin-spinning')
  expect(spinner()).not.toBeNull()
  expect(screen.queryByText('No tenants.')).toBeNull()
  expect(screen.queryByRole('button', { name: 'Next page' })).toBeNull()

  respond(page([tenant('Acme')]))
  expect(await row(/Acme/)).toBeTruthy()
  expect(spinner()).toBeNull()
})

const users = (list: [string, 'active' | 'deactivated'][]) =>
  new Response(
    JSON.stringify({
      users: list.map(([name, status]) => ({ id: `id-${name}`, username: name, display_name: name, status })),
      next_page_token: '',
    }),
  )

const fill = async (name: string, admin: string) => {
  fireEvent.click(await screen.findByRole('button', { name: 'New tenant' }))
  fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value: name } })
  fireEvent.mouseDown(screen.getByRole('combobox', { name: 'First admin' }))
  fireEvent.click(await screen.findByTitle(`${admin} (${admin})`))
  fireEvent.click(button('Create tenant'))
}

// Answers the list, the user search and, with create, the new tenant.
const serveCreate = (create: () => Response) => {
  let lists = 0
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (url, init) => {
    if ((url as string).startsWith('/v1/platform/users')) return users([['ann', 'active'], ['ben', 'deactivated']])
    if (init?.method === 'POST') return create()
    return page(lists++ === 0 ? [] : [tenant('Initech')])
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

test('creates a tenant with its first admin and loads the list again', async () => {
  const fetchMock = serveCreate(() => new Response(JSON.stringify({ tenant: tenant('Initech') })))
  open()
  await fill('Initech', 'ann')
  expect(await row(/Initech/)).toBeTruthy()
  const post = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST')
  expect(post).toMatchObject(['/v1/platform/tenants', { body: '{"name":"Initech","admin_user_id":"id-ann"}' }])
  expect(screen.queryByRole('dialog')).toBeNull()
})

test('a refused tenant keeps the form and shows the message', async () => {
  serveCreate(() => new Response('{"message":"user is deactivated"}', { status: 400 }))
  open()
  await fill('Initech', 'ann')
  expect(await screen.findByText('user is deactivated')).toBeTruthy()
  expect((screen.getByRole('textbox', { name: 'Name' }) as HTMLInputElement).value).toBe('Initech')
})

test('a deactivated user cannot be picked as the first admin', async () => {
  serveCreate(() => new Response('{}'))
  open()
  fireEvent.click(await screen.findByRole('button', { name: 'New tenant' }))
  fireEvent.mouseDown(screen.getByRole('combobox', { name: 'First admin' }))
  const option = await screen.findByTitle('ben (ben), deactivated')
  expect(option.className).toContain('option-disabled')
})

test('who may not list tenants is offered no new one', async () => {
  serve({ '/v1/platform/tenants': () => new Response('{}', { status: 403 }) })
  open()
  expect(await screen.findByText('You are not allowed to see tenants.')).toBeTruthy()
  expect(screen.queryByRole('button', { name: 'New tenant' })).toBeNull()
})
