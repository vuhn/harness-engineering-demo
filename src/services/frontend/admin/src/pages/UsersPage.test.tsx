import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from '../App'
import { getToken } from '../api/session'
import type { User } from '../api/users'

beforeEach(() => sessionStorage.setItem('knowledge-hub.access-token', 't1'))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

const user = (name: string, extra: Partial<User> = {}): User => ({
  id: name,
  username: name,
  display_name: `${name} Smith`,
  status: 'active',
  platform_admin: false,
  created_at: '2026-12-14T00:00:00Z',
  ...extra,
})

const page = (users: User[], next = '') => new Response(JSON.stringify({ users, next_page_token: next }))

// Answers by address; a new Response for each call, since a body is read once.
const serve = (answers: Record<string, () => Response>) => {
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (url) => answers[url as string]())
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const open = () =>
  render(
    <MemoryRouter initialEntries={['/users']}>
      <App />
    </MemoryRouter>,
  )

const row = (name: RegExp) => screen.findByRole('row', { name })
const button = (name: string) => screen.getByRole('button', { name }) as HTMLButtonElement
const search = (term: string) => {
  const box = screen.getByRole('searchbox', { name: 'Search by username or display name' })
  fireEvent.change(box, { target: { value: term } })
  fireEvent.click(button('Search'))
}

test('lists the users with their status and role', async () => {
  const fetchMock = serve({
    '/v1/platform/users': () => page([user('ann', { platform_admin: true }), user('ben', { status: 'deactivated' })]),
  })
  open()
  expect(await row(/ann ann Smith Active Platform admin/)).toBeTruthy()
  expect(await row(/ben ben Smith Deactivated/)).toBeTruthy()
  expect(fetchMock.mock.calls[0]).toMatchObject(['/v1/platform/users', { headers: { Authorization: 'Bearer t1' } }])
  expect(button('Previous page').disabled).toBe(true)
  expect(button('Next page').disabled).toBe(true)
})

test('walks the pages, and a search starts at the first one', async () => {
  serve({
    '/v1/platform/users': () => page([user('ann')], 'n1'),
    '/v1/platform/users?page_token=n1': () => page([user('ben')]),
    '/v1/platform/users?query=c%26d': () => page([user('cat')]),
  })
  open()
  await row(/ann/)
  fireEvent.click(button('Next page'))
  expect(await row(/ben/)).toBeTruthy()
  search('c&d')
  expect(await row(/cat/)).toBeTruthy()
  expect(button('Previous page').disabled).toBe(true)
})

test('says so when nobody is found', async () => {
  serve({ '/v1/platform/users': () => page([]) })
  open()
  expect(await screen.findByText('No users.')).toBeTruthy()
})

test('a user who is not a platform admin sees not allowed and no rows', async () => {
  const refused = () => new Response('{"message":"permission denied"}', { status: 403 })
  serve({ '/v1/platform/users': refused, '/v1/platform/users?query=a': refused })
  open()
  expect(await screen.findByText('You are not allowed to see users.')).toBeTruthy()
  expect(screen.queryByRole('table')).toBeNull()
  expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull()
  expect(screen.queryByRole('button', { name: 'New user' })).toBeNull()
  expect(getToken()).toBe('t1')

  // nor while a search of theirs is on its way
  search('a')
  expect(screen.queryByRole('button', { name: 'New user' })).toBeNull()
  expect(await screen.findByText('You are not allowed to see users.')).toBeTruthy()
})

test('a failure shows the message and can be tried again', async () => {
  let calls = 0
  serve({ '/v1/platform/users': () => (calls++ === 0 ? new Response('{}', { status: 503 }) : page([user('ann')])) })
  open()
  expect(await screen.findByText('The server is unavailable. Try again in a moment.')).toBeTruthy()
  fireEvent.click(button('Try again'))
  expect(await row(/ann/)).toBeTruthy()
})

const fill = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } })
const openForm = async () => {
  await row(/ann/)
  fireEvent.click(button('New user'))
  await screen.findByRole('dialog', { name: 'New user' })
}

test('creating a user opens their page', async () => {
  const ben = user('ben')
  const fetchMock = serve({
    '/v1/platform/users': () => page([user('ann')]),
    '/v1/platform/users/ben': () => new Response(JSON.stringify({ user: ben, memberships: [] })),
  })
  fetchMock.mockImplementation(async (url, init) => {
    if (init?.method === 'POST') return new Response(JSON.stringify({ user: ben }))
    return url === '/v1/platform/users' ? page([user('ann')]) : new Response(JSON.stringify({ user: ben, memberships: [] }))
  })
  open()
  await openForm()
  fill('Username', 'ben')
  fill('Display name', 'ben Smith')
  fill('Initial password', 'a long password')
  fireEvent.click(button('Create user'))

  expect(await screen.findByRole('heading', { level: 1, name: 'ben Smith' })).toBeTruthy()
  const post = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST')
  expect(post?.[0]).toBe('/v1/platform/users')
  expect(JSON.parse(post?.[1]?.body as string)).toEqual({
    username: 'ben',
    display_name: 'ben Smith',
    password: 'a long password',
  })
})

test('a taken username shows the message and keeps the form', async () => {
  const fetchMock = serve({})
  fetchMock.mockImplementation(async (_, init) =>
    init?.method === 'POST'
      ? new Response('{"message":"username is already taken"}', { status: 409 })
      : page([user('ann')]),
  )
  open()
  await openForm()
  fill('Username', 'Ann')
  fill('Display name', 'Ann')
  fill('Initial password', 'a long password')
  fireEvent.click(button('Create user'))

  expect(await screen.findByText('username is already taken')).toBeTruthy()
  expect((screen.getByLabelText('Username') as HTMLInputElement).value).toBe('Ann')
  expect((screen.getByLabelText('Initial password') as HTMLInputElement).value).toBe('a long password')
})

test('the form holds values outside the length limits back', async () => {
  const fetchMock = serve({ '/v1/platform/users': () => page([user('ann')]) })
  open()
  await openForm()
  // two characters, though four UTF-16 units
  fill('Username', '😀😀')
  fill('Initial password', 'short pass!')
  fireEvent.click(button('Create user'))

  expect(await screen.findByText('Username must be 3 to 64 characters.')).toBeTruthy()
  expect(await screen.findByText('Display name must be 1 to 200 characters.')).toBeTruthy()
  expect(await screen.findByText('Password must be 12 to 128 characters.')).toBeTruthy()
  expect(fetchMock.mock.calls.every(([, init]) => init?.method === 'GET')).toBe(true)
})
