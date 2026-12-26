import { FileOutlined, FolderFilled } from '@ant-design/icons'
import { Link } from 'react-router'
import type { Item } from '../api/folders'
import { FolderMenu, type FolderChange } from './FolderMenu'

interface Props {
  tenantId: string
  items: Item[]
  onPick: (change: FolderChange, folder: Item) => void
}

const day = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' })

const size = (bytes: number) => {
  if (bytes < 1000) return `${bytes} B`
  if (bytes < 1_000_000) return `${Math.round(bytes / 1000)} KB`
  return `${(bytes / 1_000_000).toFixed(1)} MB`
}

/** Folders, which open, and documents, which have no page yet. */
export function ItemTable({ tenantId, items, onPick }: Props) {
  return (
    <table className="items">
      <thead>
        <tr>
          <th scope="col">Name</th>
          <th scope="col">Changed</th>
          <th scope="col">Size</th>
          <th scope="col">
            <span className="visually-hidden">Actions</span>
          </th>
        </tr>
      </thead>
      <tbody>
        {items.map((item) => (
          <tr key={item.id}>
            <td className="item-name">
              {item.kind === 'folder' ? (
                <Link to={`/tenants/${tenantId}/folders/${item.id}`}>
                  <FolderFilled aria-hidden />
                  {item.name}
                </Link>
              ) : (
                <span>
                  <FileOutlined aria-hidden />
                  {item.name}
                </span>
              )}
            </td>
            <td>{day.format(new Date(item.updated_at))}</td>
            <td>{item.kind === 'document' && size(item.size_bytes)}</td>
            <td>
              {item.kind === 'folder' && (
                <FolderMenu tenantId={tenantId} folder={item} onPick={(change) => onPick(change, item)} />
              )}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
