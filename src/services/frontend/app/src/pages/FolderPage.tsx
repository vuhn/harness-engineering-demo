import { Breadcrumb, Spin, Typography } from 'antd'
import { useCallback } from 'react'
import { Link, useOutletContext, useParams } from 'react-router'
import { ApiError } from '../api/client'
import { getFolder } from '../api/folders'
import type { MyTenant } from '../api/tenants'
import { FolderContent } from '../components/FolderContent'
import { LoadError } from '../components/LoadError'
import { useLoad } from '../components/useLoad'

/** One folder of the open tenant: the way to it, then its content. */
export function FolderPage() {
  const tenant = useOutletContext<MyTenant>()
  const { folderId = '' } = useParams()
  const { data: folder, error, loading, retry } = useLoad(
    useCallback(() => getFolder(tenant.id, folderId), [tenant.id, folderId]),
  )
  const top = `/tenants/${tenant.id}`

  if (loading) return <Spin className="page-spin" description="Loading the folder" />
  // 400: the address holds no ID at all.
  if (error instanceof ApiError && (error.status === 404 || error.status === 400)) {
    return (
      <>
        <Typography.Title level={1}>Folder not found</Typography.Title>
        <Typography.Paragraph>
          It does not exist, was deleted, or you may not see it. <Link to={top}>Go to the folders of {tenant.name}</Link>
        </Typography.Paragraph>
      </>
    )
  }
  if (!folder) return <LoadError error={error} failed="The folder could not be loaded." onRetry={retry} />
  return (
    <>
      <nav aria-label="Path">
        <Breadcrumb
          items={[
            { title: <Link to={top}>{tenant.name}</Link> },
            ...folder.ancestors.map(({ id, name }) => ({ title: <Link to={`${top}/folders/${id}`}>{name}</Link> })),
          ]}
        />
      </nav>
      <Typography.Title level={1}>{folder.name}</Typography.Title>
      <FolderContent
        key={folder.id}
        tenant={tenant}
        folderId={folder.id}
        canCreate={folder.allowed_actions.includes('create')}
      />
    </>
  )
}
