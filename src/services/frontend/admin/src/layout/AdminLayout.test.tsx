import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, expect, test } from 'vitest'
import { AdminLayout } from './AdminLayout'

const wideScreen = window.matchMedia

afterEach(() => {
  cleanup()
  window.matchMedia = wideScreen
})

const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <AdminLayout />
    </MemoryRouter>,
  )

const narrowScreen = () => {
  window.matchMedia = (query) => ({ ...wideScreen(query), matches: true })
}

const menuItem = (name: RegExp) => screen.getByRole('menuitem', { name })

test('the menu highlights the section in the address', () => {
  renderAt('/tenants/blue-harbor')
  expect(menuItem(/Tenants/).className).toContain('ant-menu-item-selected')
  expect(menuItem(/Home/).className).not.toContain('ant-menu-item-selected')
})

test('a wide screen shows the menu without a menu button', () => {
  renderAt('/')
  expect(screen.queryByRole('button', { name: 'Menu' })).toBeNull()
  expect(screen.getByRole('navigation', { name: 'Main' }).hasAttribute('inert')).toBe(false)
})

test('a narrow screen keeps the menu closed until its button opens it', async () => {
  narrowScreen()
  renderAt('/')
  const button = screen.getByRole('button', { name: 'Menu' })
  const nav = screen.getByRole('navigation', { name: 'Main' })
  expect(button.getAttribute('aria-expanded')).toBe('false')
  expect(nav.hasAttribute('inert')).toBe(true)

  fireEvent.click(button)
  expect(button.getAttribute('aria-expanded')).toBe('true')
  expect(nav.hasAttribute('inert')).toBe(false)

  fireEvent.click(screen.getByRole('link', { name: 'Home' }))
  expect(button.getAttribute('aria-expanded')).toBe('false')
  await waitFor(() => expect(document.activeElement).toBe(button))
})

test('the menu leads to the platform admins', () => {
  renderAt('/admins')
  expect(screen.getByRole('link', { name: 'Platform admins' }).getAttribute('href')).toBe('/admins')
  expect(menuItem(/Platform admins/).className).toContain('ant-menu-item-selected')
  expect(menuItem(/Platform admins/).getAttribute('aria-disabled')).not.toBe('true')
})
