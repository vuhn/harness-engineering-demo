import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, expect, test, vi } from 'vitest'
import { App } from '../App'
import { getToken } from '../api/session'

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

const answer = (status: number, body: object) => {
  const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(new Response(JSON.stringify(body), { status }))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const submit = () => {
  fireEvent.change(screen.getByLabelText('Username'), { target: { value: 'admin' } })
  fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'secret' } })
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
}

const home = () => screen.findByRole('heading', { level: 1, name: 'Platform overview' })

test.each(['/', '/nope'])('without a token %s shows the sign-in page', (path) => {
  renderAt(path)
  expect(screen.getByRole('button', { name: 'Sign in' })).toBeTruthy()
  expect(screen.queryByRole('navigation')).toBeNull()
})

test('signing in keeps the token and opens the home page, signing out drops it', async () => {
  const fetchMock = answer(200, { access_token: 't1', expires_in: 3600 })
  renderAt('/login')
  submit()
  expect(await home()).toBeTruthy()
  expect(getToken()).toBe('t1')
  expect(fetchMock.mock.calls[0]).toMatchObject(['/v1/auth/login', { body: '{"username":"admin","password":"secret"}' }])

  fireEvent.click(screen.getByRole('button', { name: /Sign out/ }))
  expect(screen.getByRole('button', { name: 'Sign in' })).toBeTruthy()
  expect(getToken()).toBeNull()
})

test.each([
  [401, 'Wrong username or password.'],
  [429, 'Too many attempts. Wait a few minutes, then try again.'],
  [503, 'The server is unavailable. Try again in a moment.'],
])('a %i shows a message and keeps the form', async (status, message) => {
  answer(status, { message: 'from the server' })
  renderAt('/login')
  submit()
  expect(await screen.findByText(message)).toBeTruthy()
  expect((screen.getByLabelText('Username') as HTMLInputElement).value).toBe('admin')
  expect(getToken()).toBeNull()
})

test('with a token the sign-in address shows the home page', async () => {
  sessionStorage.setItem('knowledge-hub.access-token', 't1')
  renderAt('/login')
  expect(await home()).toBeTruthy()
})

test('the button is disabled while the request runs and enabled after a failure', async () => {
  let respond: (response: Response) => void = () => {}
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>().mockReturnValue(
      new Promise((resolve) => {
        respond = resolve
      }),
    ),
  )
  renderAt('/login')
  const button = () => screen.getByRole('button', { name: /Sign in/ }) as HTMLButtonElement
  submit()
  await waitFor(() => expect(button().disabled).toBe(true))

  respond(new Response('{}', { status: 401 }))
  await waitFor(() => expect(button().disabled).toBe(false))
})

test('an empty form asks for both fields and calls nothing', async () => {
  const fetchMock = answer(200, {})
  renderAt('/login')
  fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
  expect(await screen.findByText('Enter your username.')).toBeTruthy()
  expect(await screen.findByText('Enter your password.')).toBeTruthy()
  expect(fetchMock).not.toHaveBeenCalled()
})
