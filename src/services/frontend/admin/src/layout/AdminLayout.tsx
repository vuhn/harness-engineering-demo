import { HomeOutlined, LogoutOutlined, MenuOutlined, SafetyOutlined, TeamOutlined, UserOutlined } from '@ant-design/icons'
import { Button, Layout, Menu } from 'antd'
import { useRef, useState } from 'react'
import { Link, Outlet, useLocation } from 'react-router'
import { clearToken } from '../api/session'

// Each key is the path of its section. Sections without a page yet stay disabled.
const menu = [
  { key: '/', icon: <HomeOutlined />, label: <Link to="/">Home</Link> },
  { key: '/tenants', icon: <TeamOutlined />, label: <Link to="/tenants">Tenants</Link> },
  { key: '/users', icon: <UserOutlined />, label: <Link to="/users">Users</Link> },
  { key: '/admins', icon: <SafetyOutlined />, label: 'Platform admins', disabled: true },
]

export function AdminLayout() {
  const section = `/${useLocation().pathname.split('/')[1]}`
  // On a narrow screen the sidebar is closed until the menu button opens it.
  const [narrow, setNarrow] = useState(false)
  const [open, setOpen] = useState(false)
  const hidden = narrow && !open
  const menuButton = useRef<HTMLButtonElement>(null)

  // Choosing a section closes the menu and puts focus back on its button.
  const closeMenu = () => {
    setOpen(false)
    // Wait for the key press to end, or Enter also presses the button and reopens the menu.
    requestAnimationFrame(() => menuButton.current?.focus())
  }

  return (
    <Layout className="admin-shell">
      {/* Before the sidebar, so that Tab goes from the button into the menu it opens. */}
      {narrow && (
        <div className="admin-topbar">
          <Button
            ref={menuButton}
            icon={<MenuOutlined />}
            aria-label="Menu"
            aria-expanded={open}
            aria-controls="admin-sidebar"
            onClick={() => setOpen(!open)}
          />
        </div>
      )}
      <Layout hasSider>
        <Layout.Sider
          id="admin-sidebar"
          theme="light"
          width={232}
          breakpoint="lg"
          collapsedWidth={0}
          collapsed={hidden}
          trigger={null}
          onBreakpoint={(isNarrow) => {
            setNarrow(isNarrow)
            setOpen(false)
          }}
        >
          {/* inert keeps the hidden links out of the tab order. */}
          <nav aria-label="Main" inert={hidden}>
            <div className="admin-brand">Knowledge Hub admin</div>
            <Menu mode="inline" selectedKeys={[section]} items={menu} onClick={closeMenu} />
            <Button className="admin-sign-out" type="text" icon={<LogoutOutlined />} onClick={clearToken}>
              Sign out
            </Button>
          </nav>
        </Layout.Sider>
        <Layout.Content className="admin-content">
          <Outlet />
        </Layout.Content>
      </Layout>
    </Layout>
  )
}
