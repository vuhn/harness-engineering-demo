import { LogoutOutlined } from '@ant-design/icons'
import { Button, Typography } from 'antd'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { clearToken } from '../api/session'

interface Props {
  /** The open tenant, shown as a tab on the page. */
  tab?: ReactNode
  children: ReactNode
}

/** The frame of every page behind sign-in. */
export function Shell({ tab, children }: Props) {
  return (
    <>
      <header className="shell-bar">
        <Typography.Text className="shell-brand">
          <Link to="/" style={{ color: 'inherit' }}>
            Knowledge Hub
          </Link>
        </Typography.Text>
        {tab && <div className="tenant-tab">{tab}</div>}
        <Button className="shell-sign-out" type="text" icon={<LogoutOutlined />} onClick={clearToken}>
          Sign out
        </Button>
      </header>
      <main className="sheet">{children}</main>
    </>
  )
}
