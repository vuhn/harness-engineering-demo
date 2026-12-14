import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, expect, test } from 'vitest'
import { App } from './App'

afterEach(cleanup)

const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  )

test('the home page lists the sample tenants with their status', () => {
  renderAt('/')
  expect(screen.getByRole('heading', { level: 1, name: 'Platform overview' })).toBeTruthy()
  expect(screen.getByRole('row', { name: /Northfield Suspended/ })).toBeTruthy()
  expect(screen.getByText('3 tenants, 12 users and 1 platform admin.')).toBeTruthy()
})

test('an unknown address goes to the home page', () => {
  renderAt('/nope')
  expect(screen.getByRole('heading', { level: 1, name: 'Platform overview' })).toBeTruthy()
})
