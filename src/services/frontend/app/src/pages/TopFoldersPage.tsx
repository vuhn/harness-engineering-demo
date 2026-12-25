import { Typography } from 'antd'
import { useOutletContext } from 'react-router'
import type { MyTenant } from '../api/tenants'
import { FolderContent } from '../components/FolderContent'

/** The top-level folders of the open tenant. */
export function TopFoldersPage() {
  const tenant = useOutletContext<MyTenant>()
  return (
    <>
      <Typography.Title level={1}>{tenant.name}</Typography.Title>
      <FolderContent key={tenant.id} tenant={tenant} folderId="" canCreate />
    </>
  )
}
