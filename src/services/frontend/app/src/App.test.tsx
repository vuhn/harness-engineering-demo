import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, useLocation } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from './App'
import { getToken, setToken } from './api/session'

beforeEach(() => setToken('t'))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const acme = { id: 'a1', name: 'Acme', role: 'tenant_admin' }
const globex = { id: 'b2', name: 'Globex', role: 'member' }
const initech = { id: 'c3', name: 'Initech', role: 'custom' }

/** Answers the calls in turn, and the last answer from then on. */
const answer = (...answers: [status: number, body: object][]) => {
  let call = 0
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async () => {
    const [status, body] = answers[Math.min(call++, answers.length - 1)]
    return new Response(JSON.stringify(body), { status })
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}
// items: the open tenant then lists its folders, which are not the subject here
const page = (tenants: object[], next = ''): [number, object] => [200, { tenants, items: [], next_page_token: next }]

const Address = () => <output aria-label="address">{useLocation().pathname}</output>
const address = () => screen.getByLabelText('address').textContent

const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
      <Address />
    </MemoryRouter>,
  )
const heading = (name: string) => screen.findByRole('heading', { level: 1, name })

test('the tenant choice lists each tenant with the role, linked to its address', async () => {
  answer(page([acme, globex, initech]))
  renderAt('/')
  expect(await heading('Choose a tenant')).toBeTruthy()
  const links = await screen.findAllByRole('link', { name: /Acme|Globex|Initech/ })
  expect(links.map((link) => [link.textContent, link.getAttribute('href')])).toEqual([
    ['AcmeTenant admin', '/tenants/a1'],
    ['GlobexMember', '/tenants/b2'],
    ['InitechCustom role', '/tenants/c3'],
  ])
})

test('every page of tenants is read', async () => {
  const fetchMock = answer(page([acme], 'n/1'), page([globex]))
  renderAt('/')
  expect(await screen.findByRole('link', { name: /Globex/ })).toBeTruthy()
  expect(screen.getByRole('link', { name: /Acme/ })).toBeTruthy()
  expect(fetchMock.mock.calls.map(([url]) => url)).toEqual([
    '/v1/tenants?page_size=100',
    '/v1/tenants?page_size=100&page_token=n%2F1',
  ])
})

test('a user in no tenant is told what to do', async () => {
  answer(page([]))
  renderAt('/')
  expect(await screen.findByText(/You are not in an active tenant yet\. Ask your administrator/)).toBeTruthy()
})

test.each(['/', '/tenants/a1'])('a failure at %s shows a message, and trying again loads', async (path) => {
  answer([503, {}], page([acme]))
  renderAt(path)
  expect(await screen.findByText('The server is unavailable. Try again in a moment.')).toBeTruthy()
  fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
  expect((await screen.findAllByText('Acme')).length).toBeGreaterThan(0)
})

test.each(['/', '/tenants/a1'])('a 401 at %s returns to sign-in', async (path) => {
  answer([401, { message: 'unauthenticated' }])
  renderAt(path)
  expect(await screen.findByRole('button', { name: 'Sign in' })).toBeTruthy()
  expect(getToken()).toBeNull()
  expect(address()).toBe('/login')
})

test('choosing a tenant opens it, and the switch changes the address', async () => {
  answer(page([acme, globex]))
  renderAt('/')
  fireEvent.click(await screen.findByRole('link', { name: /Acme/ }))
  expect(await heading('Acme')).toBeTruthy()
  expect(address()).toBe('/tenants/a1')

  fireEvent.mouseDown(screen.getByRole('combobox', { name: 'Switch tenant' }))
  fireEvent.click(await screen.findByTitle('Globex'))
  expect(await heading('Globex')).toBeTruthy()
  expect(address()).toBe('/tenants/b2')
})

test('with one tenant there is nothing to switch to', async () => {
  answer(page([acme]))
  renderAt('/tenants/A1')
  expect(await heading('Acme')).toBeTruthy()
  expect(screen.queryByRole('combobox')).toBeNull()
})

test('a tenant that is not in the list is not found', async () => {
  answer(page([acme]))
  renderAt('/tenants/zz')
  expect(await heading('Tenant not found')).toBeTruthy()
  expect(screen.getByRole('link', { name: 'Choose another tenant' }).getAttribute('href')).toBe('/')
  expect(screen.queryByText('Acme')).toBeNull()
})

test('an unknown address goes to the tenant choice', async () => {
  answer(page([acme]))
  renderAt('/nope')
  expect(await heading('Choose a tenant')).toBeTruthy()
  expect(address()).toBe('/')
})
