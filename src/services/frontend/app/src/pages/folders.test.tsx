import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter, useLocation } from 'react-router'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { App } from '../App'
import { setToken } from '../api/session'

beforeEach(() => setToken('t'))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  sessionStorage.clear()
})

type Answer = [status: number, body: object]

const item = (id: string, name: string, kind = 'folder', size_bytes = 0) => ({
  id,
  kind,
  name,
  content_type: '',
  size_bytes,
  updated_at: '2026-01-02T03:04:05Z',
})
const items = (list: object[], next = ''): Answer => [200, { items: list, next_page_token: next }]
const folder = (id: string, name: string, allowed: string[], ancestors: object[] = []): Answer => [
  200,
  { folder: { id, name, ancestors, allowed_actions: allowed } },
]
const refused = (status: number, message: string, reason: string): Answer => [
  status,
  { message, details: [{ '@type': 'type.googleapis.com/google.rpc.ErrorInfo', reason }] },
]
const all = ['create', 'edit', 'move', 'delete']

const top = '/v1/tenants/a1/folders'

/**
 * Answers each "METHOD path" with its answers in turn, the last one from then on.
 * A request without an answer fails the test by its 599.
 */
const serve = (routes: Record<string, Answer | Answer[]>) => {
  const tenants: Answer = [200, { tenants: [{ id: 'a1', name: 'Acme', role: 'member' }], next_page_token: '' }]
  const queues = new Map(
    Object.entries({ 'GET /v1/tenants?page_size=100': tenants, ...routes }).map(([route, answers]) => [
      route,
      (Array.isArray(answers[0]) ? [...answers] : [answers]) as Answer[],
    ]),
  )
  const fetchMock = vi.fn<typeof fetch>().mockImplementation(async (url, init) => {
    const queue = queues.get(`${init?.method} ${String(url)}`)
    const [status, body] = (queue && queue.length > 1 ? queue.shift() : queue?.[0]) ?? [599, {}]
    return new Response(JSON.stringify(body), { status })
  })
  vi.stubGlobal('fetch', fetchMock)
  return {
    /** The requests that change something, as [method, url, body]. */
    changes: () =>
      fetchMock.mock.calls
        .filter(([, init]) => init?.method !== 'GET')
        .map(([url, init]) => [init?.method, url, init?.body === undefined ? undefined : JSON.parse(String(init.body))]),
    reads: (url: string) => fetchMock.mock.calls.filter(([u, init]) => u === url && init?.method === 'GET').length,
  }
}

const Address = () => <output aria-label="address">{useLocation().pathname}</output>
const renderAt = (path: string) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
      <Address />
    </MemoryRouter>,
  )

const names = () =>
  screen
    .getAllByRole('row')
    .slice(1)
    .map((row) => within(row).getAllByRole('cell')[0].textContent?.trim())
const click = (name: string | RegExp) => fireEvent.click(screen.getByRole('button', { name }))
const pick = async (folderName: string, action: string) => {
  fireEvent.click(await screen.findByRole('button', { name: `Actions for ${folderName}` }))
  fireEvent.click(await screen.findByRole('menuitem', { name: action }))
}
const typeName = (name: string) => fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value: name } })
const dialogGone = () => waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())

test('the top level lists folders, and opening one shows the way to it and its content', async () => {
  serve({
    [`GET ${top}`]: items([item('f1', 'Engineering')]),
    [`GET ${top}/f1`]: folder('f1', 'Engineering', all),
    [`GET ${top}/f1/children`]: items([item('f2', 'Design'), item('d1', 'roadmap.md', 'document', 10240)]),
    [`GET ${top}/f2`]: folder('f2', 'Design', all, [{ id: 'f1', name: 'Engineering' }]),
    [`GET ${top}/f2/children`]: items([]),
  })
  renderAt('/tenants/a1')
  fireEvent.click(await screen.findByRole('link', { name: 'Engineering' }))
  expect(await screen.findByRole('heading', { level: 1, name: 'Engineering' })).toBeTruthy()
  expect(await screen.findByText('roadmap.md')).toBeTruthy()
  expect(names()).toEqual(['Design', 'roadmap.md'])
  // a document has no page and no menu
  expect(screen.queryByRole('link', { name: 'roadmap.md' })).toBeNull()
  expect(screen.queryByRole('button', { name: 'Actions for roadmap.md' })).toBeNull()
  expect(screen.getByText('10 KB')).toBeTruthy()

  fireEvent.click(screen.getByRole('link', { name: 'Design' }))
  expect(await screen.findByText('This folder is empty.')).toBeTruthy()
  expect(screen.getByLabelText('address').textContent).toBe('/tenants/a1/folders/f2')
  const path = within(screen.getByRole('navigation', { name: 'Path' })).getAllByRole('link')
  expect(path.map((link) => [link.textContent, link.getAttribute('href')])).toEqual([
    ['Acme', '/tenants/a1'],
    ['Engineering', '/tenants/a1/folders/f1'],
  ])
})

test('show more adds the next page, and a failure keeps what is shown', async () => {
  serve({
    [`GET ${top}`]: items([item('f1', 'A')], 'n/1'),
    [`GET ${top}?page_token=n%2F1`]: [[503, {}], items([item('f2', 'B')])],
  })
  renderAt('/tenants/a1')
  fireEvent.click(await screen.findByRole('button', { name: 'Show more' }))
  fireEvent.click(await screen.findByRole('button', { name: 'Try again' }))
  expect(await screen.findByRole('link', { name: 'B' })).toBeTruthy()
  expect(names()).toEqual(['A', 'B'])
  expect(screen.queryByRole('button', { name: 'Show more' })).toBeNull()
})

test('a folder is created where the user is, with the name trimmed', async () => {
  const api = serve({
    [`GET ${top}/f1`]: folder('f1', 'Engineering', all),
    [`GET ${top}/f1/children`]: [items([]), items([item('f9', 'Plans')])],
    [`POST ${top}`]: folder('f9', 'Plans', all),
  })
  renderAt('/tenants/a1/folders/f1')
  fireEvent.click(await screen.findByRole('button', { name: 'New folder' }))
  typeName('   ')
  click('Create folder')
  expect(await screen.findByText('Enter a name of 1 to 255 characters.')).toBeTruthy()
  expect(api.changes()).toEqual([])

  typeName(' Plans ')
  click('Create folder')
  expect(await screen.findByRole('link', { name: 'Plans' })).toBeTruthy()
  await dialogGone()
  expect(api.changes()).toEqual([['POST', top, { name: 'Plans', parent_folder_id: 'f1' }]])
})

test('a refused creation keeps what was typed, and closing reads the list again', async () => {
  const api = serve({ [`GET ${top}`]: items([]), [`POST ${top}`]: refused(400, 'too deep', 'tree_too_deep') })
  renderAt('/tenants/a1')
  expect(await screen.findByText(/You have no folders here yet/)).toBeTruthy()
  click('New folder')
  typeName('Plans')
  click('Create folder')
  expect(await screen.findByText('Folders can be nested at most 32 levels deep.')).toBeTruthy()
  expect((screen.getByRole('textbox', { name: 'Name' }) as HTMLInputElement).value).toBe('Plans')
  expect(api.reads(top)).toBe(1)
  click('Cancel')
  await waitFor(() => expect(api.reads(top)).toBe(2))
})

test('a folder is renamed from its menu', async () => {
  const api = serve({
    [`GET ${top}`]: [items([item('f1', 'Old')]), items([item('f1', 'New')])],
    [`GET ${top}/f1`]: folder('f1', 'Old', all),
    [`PATCH ${top}/f1`]: folder('f1', 'New', all),
  })
  renderAt('/tenants/a1')
  await pick('Old', 'Rename')
  expect((screen.getByRole('textbox', { name: 'Name' }) as HTMLInputElement).value).toBe('Old')
  typeName('New')
  click('Rename')
  expect(await screen.findByRole('link', { name: 'New' })).toBeTruthy()
  expect(api.changes()).toEqual([['PATCH', `${top}/f1`, { name: 'New' }]])
})

test('a folder is moved into one picked from the top level down', async () => {
  const api = serve({
    [`GET ${top}`]: items([item('f1', 'Engineering'), item('f2', 'Archive')]),
    [`GET ${top}/f1`]: folder('f1', 'Engineering', all),
    [`GET ${top}/f2/children`]: items([item('f3', '2025'), item('d1', 'notes.txt', 'document', 5)]),
    [`GET ${top}/f3/children`]: items([]),
    [`POST ${top}/f1:move`]: folder('f1', 'Engineering', all),
  })
  renderAt('/tenants/a1')
  await pick('Engineering', 'Move')
  const dialog = within(await screen.findByRole('dialog'))
  const choices = () => within(dialog.getByRole('list', { name: 'Folders' })).getAllByRole('button').map((b) => b.textContent)
  const here = () => dialog.getByRole('button', { name: 'Move here' }) as HTMLButtonElement
  // not the folder itself, and not where it is now
  await waitFor(() => expect(choices()).toEqual(['Archive']))
  expect(here().disabled).toBe(true)

  fireEvent.click(dialog.getByRole('button', { name: 'Archive' }))
  await waitFor(() => expect(choices()).toEqual(['2025']))
  expect(here().disabled).toBe(false)
  fireEvent.click(dialog.getByRole('button', { name: '2025' }))
  expect(await dialog.findByText('There are no folders to open here.')).toBeTruthy()
  fireEvent.click(dialog.getByRole('button', { name: 'Archive' })) // back up by the path
  await waitFor(() => expect(choices()).toEqual(['2025']))
  fireEvent.click(here())
  await dialogGone()
  expect(api.changes()).toEqual([['POST', `${top}/f1:move`, { destination_folder_id: 'f2' }]])
})

test('a destination on a later page can be picked', async () => {
  const api = serve({
    [`GET ${top}`]: items([item('f1', 'Engineering')], 'n1'),
    [`GET ${top}?page_token=n1`]: items([item('f2', 'Zoo')]),
    [`GET ${top}/f1`]: folder('f1', 'Engineering', all),
    [`GET ${top}/f2/children`]: items([]),
    [`POST ${top}/f1:move`]: folder('f1', 'Engineering', all),
  })
  renderAt('/tenants/a1')
  await pick('Engineering', 'Move')
  const dialog = within(await screen.findByRole('dialog'))
  fireEvent.click(await dialog.findByRole('button', { name: 'Show more' }))
  fireEvent.click(await dialog.findByRole('button', { name: 'Zoo' }))
  fireEvent.click(dialog.getByRole('button', { name: 'Move here' }))
  await dialogGone()
  expect(api.changes()).toEqual([['POST', `${top}/f1:move`, { destination_folder_id: 'f2' }]])
})

test('a folder is moved to the top level', async () => {
  const api = serve({
    [`GET ${top}`]: items([item('f1', 'Engineering')]),
    [`GET ${top}/f1`]: folder('f1', 'Engineering', all),
    [`GET ${top}/f1/children`]: items([item('f2', 'Design')]),
    [`GET ${top}/f2`]: folder('f2', 'Design', all),
    [`POST ${top}/f2:move`]: folder('f2', 'Design', all),
  })
  renderAt('/tenants/a1/folders/f1')
  await pick('Design', 'Move')
  fireEvent.click(await screen.findByRole('button', { name: 'Move here' }))
  await dialogGone()
  expect(api.changes()).toEqual([['POST', `${top}/f2:move`, { destination_folder_id: '' }]])
})

test('deleting asks first and names the folder', async () => {
  const api = serve({
    [`GET ${top}`]: [items([item('f1', 'Old')]), items([])],
    [`GET ${top}/f1`]: folder('f1', 'Old', all),
    [`DELETE ${top}/f1`]: [200, {}],
  })
  renderAt('/tenants/a1')
  await pick('Old', 'Delete')
  expect(await screen.findByText('Delete "Old"?')).toBeTruthy()
  expect(api.changes()).toEqual([])
  click('Delete folder')
  expect(await screen.findByText(/You have no folders here yet/)).toBeTruthy()
  expect(api.changes()).toEqual([['DELETE', `${top}/f1`, undefined]])
})

interface FailureCase {
  answer: Answer
  message: string
}
test.each<FailureCase>([
  { answer: [403, { message: 'forbidden' }], message: 'You are not allowed to delete this folder.' },
  { answer: refused(404, 'not found', 'not_found'), message: 'The folder is no longer there.' },
  { answer: [503, {}], message: 'The server is unavailable. Try again in a moment.' },
])('a change that failed says why: $message', async ({ answer, message }) => {
  serve({
    [`GET ${top}`]: items([item('f1', 'Old')]),
    [`GET ${top}/f1`]: folder('f1', 'Old', all),
    [`DELETE ${top}/f1`]: answer,
  })
  renderAt('/tenants/a1')
  await pick('Old', 'Delete')
  click('Delete folder')
  expect(await screen.findByText(message)).toBeTruthy()
  expect(screen.getByRole('dialog')).toBeTruthy()
})

interface MenuCase {
  answer: Answer
  want: string[]
}
test.each<MenuCase>([
  { answer: folder('f2', 'Design', ['edit', 'delete']), want: ['Rename', 'Delete'] },
  { answer: folder('f2', 'Design', []), want: ['You can only view this folder'] },
  { answer: refused(404, 'not found', 'not_found'), want: ['The folder is no longer there.'] },
])('the menu offers only what is allowed: $want', async ({ answer, want }) => {
  serve({
    [`GET ${top}/f1`]: folder('f1', 'Engineering', ['edit']),
    [`GET ${top}/f1/children`]: items([item('f2', 'Design')]),
    [`GET ${top}/f2`]: answer,
  })
  renderAt('/tenants/a1/folders/f1')
  fireEvent.click(await screen.findByRole('button', { name: 'Actions for Design' }))
  await screen.findByRole('menuitem', { name: want[0] })
  expect(screen.getAllByRole('menuitem').map((entry) => entry.textContent)).toEqual(want)
  // and no creation inside a folder without the action
  expect(screen.queryByRole('button', { name: 'New folder' })).toBeNull()
})

test.each<[string, Answer]>([
  ['deleted or hidden', refused(404, 'not found', 'not_found')],
  ['no ID at all', refused(400, 'invalid input', 'invalid_input')],
])('a folder that cannot be found, %s, links to the top level', async (_, answer) => {
  serve({ [`GET ${top}/zz`]: answer })
  renderAt('/tenants/a1/folders/zz')
  expect(await screen.findByRole('heading', { level: 1, name: 'Folder not found' })).toBeTruthy()
  expect(screen.getByRole('link', { name: 'Go to the folders of Acme' }).getAttribute('href')).toBe('/tenants/a1')
})

test('a folder that failed to load can be tried again', async () => {
  serve({
    [`GET ${top}/f1`]: [[503, {}], folder('f1', 'Engineering', all)],
    [`GET ${top}/f1/children`]: [[503, {}], items([])],
  })
  renderAt('/tenants/a1/folders/f1')
  fireEvent.click(await screen.findByRole('button', { name: 'Try again' }))
  expect(await screen.findByRole('heading', { level: 1, name: 'Engineering' })).toBeTruthy()
  fireEvent.click(await screen.findByRole('button', { name: 'Try again' }))
  expect(await screen.findByText('This folder is empty.')).toBeTruthy()
})
