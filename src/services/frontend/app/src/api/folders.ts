import { request } from './client'

export interface Item {
  id: string
  kind: 'folder' | 'document'
  name: string
  /** 0 for a folder. */
  size_bytes: number
  updated_at: string
}

export interface ItemPage {
  items: Item[]
  /** '' on the last page. */
  next_page_token: string
}

export type FolderAction = 'create' | 'edit' | 'move' | 'delete'

export interface Folder {
  id: string
  name: string
  /** The folders above it that the caller may view, the top one first. */
  ancestors: { id: string; name: string }[]
  /** For showing buttons only: api checks every request. */
  allowed_actions: FolderAction[]
}

const folders = (tenantId: string) => `/v1/tenants/${encodeURIComponent(tenantId)}/folders`
const folder = (tenantId: string, folderId: string) => `${folders(tenantId)}/${encodeURIComponent(folderId)}`

/** One page of a folder, or of the top level when folderId is ''. */
export function listItems(tenantId: string, folderId: string, pageToken = '') {
  const query = pageToken ? `?${new URLSearchParams({ page_token: pageToken })}` : ''
  return request<ItemPage>('GET', (folderId ? `${folder(tenantId, folderId)}/children` : folders(tenantId)) + query)
}

export const getFolder = async (tenantId: string, folderId: string) =>
  (await request<{ folder: Folder }>('GET', folder(tenantId, folderId))).folder

/** parentId is '' for the top level. */
export const createFolder = (tenantId: string, parentId: string, name: string) =>
  request('POST', folders(tenantId), { name, parent_folder_id: parentId })

export const renameFolder = (tenantId: string, folderId: string, name: string) =>
  request('PATCH', folder(tenantId, folderId), { name })

/** destinationId is '' for the top level. */
export const moveFolder = (tenantId: string, folderId: string, destinationId: string) =>
  request('POST', `${folder(tenantId, folderId)}:move`, { destination_folder_id: destinationId })

export const deleteFolder = (tenantId: string, folderId: string) => request('DELETE', folder(tenantId, folderId))
