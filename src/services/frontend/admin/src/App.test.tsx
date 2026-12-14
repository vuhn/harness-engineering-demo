import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from './App'

beforeEach(() => {
  sessionStorage.setItem('knowledge-hub.access-token', 't')
  const tenants = [{ id: 'n', name: 'Northfield', status: 'suspended', tenant_admin_count: 1, member_count: 4 }]
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>().mockImplementation(async () => new Response(JSON.stringify({ tenants, next_page_token: '' }))),
  )
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  )

test('the home page lists the tenants of the API', async () => {
  renderAt('/')
  expect(screen.getByRole('heading', { level: 1, name: 'Platform overview' })).toBeTruthy()
  expect(await screen.findByRole('row', { name: /Northfield Suspended 1 4/ })).toBeTruthy()
  expect(screen.getByRole('link', { name: 'Open the tenant list' })).toBeTruthy()
})

test('an unknown address goes to the home page', () => {
  renderAt('/nope')
  expect(screen.getByRole('heading', { level: 1, name: 'Platform overview' })).toBeTruthy()
})

test('the home page says when there are more tenants than it shows', async () => {
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>().mockImplementation(async () => new Response('{"tenants":[],"next_page_token":"n1"}')),
  )
  renderAt('/')
  const link = await screen.findByRole('link', { name: 'Showing the first 50. See all tenants' })
  expect(link.getAttribute('href')).toBe('/tenants')
})
