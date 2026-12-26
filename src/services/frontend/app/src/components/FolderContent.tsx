import { FolderAddOutlined } from '@ant-design/icons'
import { Button, Spin, Typography } from 'antd'
import { useState } from 'react'
import { createFolder, deleteFolder, renameFolder, type Item } from '../api/folders'
import type { MyTenant } from '../api/tenants'
import { ChangeDialog } from './ChangeDialog'
import type { FolderChange } from './FolderMenu'
import { FolderNameDialog } from './FolderNameDialog'
import { ItemTable } from './ItemTable'
import { LoadError } from './LoadError'
import { MoveFolderDialog } from './MoveFolderDialog'
import { ShowMore } from './ShowMore'
import { useItems } from './useItems'

interface Props {
  tenant: MyTenant
  /** '' for the top level. */
  folderId: string
  canCreate: boolean
}

type Dialog = { change: 'create' } | { change: FolderChange; folder: Item }

/** What is in a folder or at the top level, and the changes of the folders in it. */
export function FolderContent({ tenant, folderId, canCreate }: Props) {
  const list = useItems(tenant.id, folderId)
  const [dialog, setDialog] = useState<Dialog>()

  const close = (tried: boolean) => {
    setDialog(undefined)
    if (tried) list.retry()
  }

  return (
    <>
      {canCreate && (
        <Button type="primary" icon={<FolderAddOutlined aria-hidden />} onClick={() => setDialog({ change: 'create' })}>
          New folder
        </Button>
      )}
      {list.loading && <Spin className="page-spin" description="Loading the content" />}
      {list.error !== undefined && (
        <LoadError error={list.error} failed="The content could not be loaded." onRetry={list.retry} />
      )}
      {list.items && list.items.length > 0 && (
        <ItemTable
          tenantId={tenant.id}
          items={list.items}
          onPick={(change, folder) => setDialog({ change, folder })}
        />
      )}
      {list.items?.length === 0 && !list.hasMore && (
        <Typography.Paragraph className="empty">
          {folderId ? 'This folder is empty.' : 'You have no folders here yet. Create one to start.'}
        </Typography.Paragraph>
      )}
      {list.items && <ShowMore list={list} />}

      {dialog?.change === 'create' && (
        <FolderNameDialog
          title="New folder"
          okText="Create folder"
          forbidden="You are not allowed to create a folder here."
          failed="The folder could not be created."
          onSave={(name) => createFolder(tenant.id, folderId, name)}
          onClose={close}
        />
      )}
      {dialog?.change === 'edit' && (
        <FolderNameDialog
          title="Rename folder"
          okText="Rename"
          name={dialog.folder.name}
          forbidden="You are not allowed to rename this folder."
          failed="The folder could not be renamed."
          onSave={(name) => renameFolder(tenant.id, dialog.folder.id, name)}
          onClose={close}
        />
      )}
      {dialog?.change === 'move' && (
        <MoveFolderDialog tenant={tenant} folder={dialog.folder} parentId={folderId} onClose={close} />
      )}
      {dialog?.change === 'delete' && (
        <ChangeDialog
          title={`Delete "${dialog.folder.name}"?`}
          okText="Delete folder"
          danger
          forbidden="You are not allowed to delete this folder."
          failed="The folder could not be deleted."
          change={async () => () => deleteFolder(tenant.id, dialog.folder.id)}
          onClose={close}
        >
          Everything inside it is deleted too. This cannot be undone.
        </ChangeDialog>
      )}
    </>
  )
}
