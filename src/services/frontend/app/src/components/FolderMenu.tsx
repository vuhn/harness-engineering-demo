import { MoreOutlined } from '@ant-design/icons'
import { Button, Dropdown } from 'antd'
import { useState } from 'react'
import { getFolder, type FolderAction, type Item } from '../api/folders'
import { explain } from './explain'

export type FolderChange = Exclude<FolderAction, 'create'>

interface Props {
  tenantId: string
  folder: Item
  onPick: (change: FolderChange) => void
}

const labels: Record<FolderChange, string> = { edit: 'Rename', move: 'Move', delete: 'Delete' }
const changes: FolderChange[] = ['edit', 'move', 'delete']

/** What can be done with a folder of a list. A list does not say, so opening the menu asks. */
export function FolderMenu({ tenantId, folder, onPick }: Props) {
  const [allowed, setAllowed] = useState<FolderChange[]>([])
  const [note, setNote] = useState('Loading')

  const ask = async () => {
    setAllowed([])
    setNote('Loading')
    try {
      const { allowed_actions } = await getFolder(tenantId, folder.id)
      setAllowed(changes.filter((change) => allowed_actions.includes(change)))
      setNote('You can only view this folder')
    } catch (error) {
      setNote(explain(error, 'You are not allowed to change this folder.', 'The menu could not be loaded.'))
    }
  }

  return (
    <Dropdown
      trigger={['click']}
      placement="bottomRight"
      onOpenChange={(open) => open && void ask()}
      menu={{
        items:
          allowed.length > 0
            ? allowed.map((change) => ({ key: change, label: labels[change], danger: change === 'delete' }))
            : [{ key: 'note', label: note, disabled: true }],
        onClick: ({ key }) => onPick(key as FolderChange),
      }}
    >
      <Button type="text" icon={<MoreOutlined aria-hidden />} aria-label={`Actions for ${folder.name}`} />
    </Dropdown>
  )
}
