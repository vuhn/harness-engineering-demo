import { FolderOutlined } from '@ant-design/icons'
import { Breadcrumb, Button, Spin, Typography } from 'antd'
import { useState } from 'react'
import { moveFolder, type Item } from '../api/folders'
import type { MyTenant } from '../api/tenants'
import { ChangeDialog } from './ChangeDialog'
import { LoadError } from './LoadError'
import { ShowMore } from './ShowMore'
import { useItems } from './useItems'

interface Props {
  tenant: MyTenant
  folder: Item
  /** The folder it is in; '' at the top level. */
  parentId: string
  onClose: (tried: boolean) => void
}

/** Picks where a folder goes, starting at the top level. */
export function MoveFolderDialog({ tenant, folder, parentId, onClose }: Props) {
  /** The folders opened so far; the last one is the destination. */
  const [path, setPath] = useState<Item[]>([])
  const destination = path.at(-1)
  const destinationId = destination?.id ?? ''
  const list = useItems(tenant.id, destinationId)
  const choices = list.items?.filter(({ kind, id }) => kind === 'folder' && id !== folder.id)
  // Folders come first, so after a document there are no more of them.
  const moreFolders = list.items?.at(-1)?.kind !== 'document'

  const step = (name: string, length: number) => ({
    title:
      length === path.length ? (
        name
      ) : (
        <Button type="link" size="small" onClick={() => setPath(path.slice(0, length))}>
          {name}
        </Button>
      ),
  })

  return (
    <ChangeDialog
      title={`Move "${folder.name}"`}
      okText="Move here"
      okDisabled={destinationId === parentId}
      forbidden="You are not allowed to move this folder there."
      failed="The folder could not be moved."
      change={async () => () => moveFolder(tenant.id, folder.id, destinationId)}
      onClose={onClose}
    >
      <Breadcrumb items={[step(tenant.name, 0), ...path.map(({ name }, i) => step(name, i + 1))]} />
      {destinationId === parentId && <Typography.Paragraph type="secondary">The folder is here now.</Typography.Paragraph>}
      {list.loading && <Spin className="page-spin" description="Loading the folders" />}
      {list.error !== undefined && (
        <LoadError error={list.error} failed="The folders could not be loaded." onRetry={list.retry} />
      )}
      {choices && (
        <>
          <ul className="folder-choices" aria-label="Folders">
            {choices.map((choice) => (
              <li key={choice.id}>
                <Button type="text" icon={<FolderOutlined aria-hidden />} onClick={() => setPath([...path, choice])}>
                  {choice.name}
                </Button>
              </li>
            ))}
          </ul>
          {choices.length === 0 && !(moreFolders && list.hasMore) && (
            <Typography.Paragraph>There are no folders to open here.</Typography.Paragraph>
          )}
          {moreFolders && <ShowMore list={list} />}
        </>
      )}
    </ChangeDialog>
  )
}
