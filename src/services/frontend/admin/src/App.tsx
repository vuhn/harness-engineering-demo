import { ConfigProvider } from 'antd'
import { Navigate, Route, Routes } from 'react-router'
import { useToken } from './api/session'
import { AdminLayout } from './layout/AdminLayout'
import { HomePage } from './pages/HomePage'
import { PlatformAdminsPage } from './pages/PlatformAdminsPage'
import { SignInPage } from './pages/SignInPage'
import { TenantPage } from './pages/TenantPage'
import { TenantsPage } from './pages/TenantsPage'
import { UserPage } from './pages/UserPage'
import { UsersPage } from './pages/UsersPage'
import { theme } from './theme'

export function App() {
  // This only chooses the page to show: the api checks every permission.
  const signedIn = useToken() !== null
  return (
    <ConfigProvider theme={theme}>
      <Routes>
        <Route path="/login" element={signedIn ? <Navigate to="/" replace /> : <SignInPage />} />
        <Route element={signedIn ? <AdminLayout /> : <Navigate to="/login" replace />}>
          <Route index element={<HomePage />} />
          <Route path="tenants" element={<TenantsPage />} />
          <Route path="tenants/:tenantId" element={<TenantPage />} />
          <Route path="users" element={<UsersPage />} />
          <Route path="users/:userId" element={<UserPage />} />
          <Route path="admins" element={<PlatformAdminsPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </ConfigProvider>
  )
}
