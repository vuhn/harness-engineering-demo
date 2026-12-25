import { ConfigProvider } from 'antd'
import { Navigate, Outlet, Route, Routes } from 'react-router'
import { useToken } from './api/session'
import { SignInPage } from './pages/SignInPage'
import { TenantPage } from './pages/TenantPage'
import { TenantsPage } from './pages/TenantsPage'
import { theme } from './theme'

export function App() {
  // This only chooses the page to show: the api checks every request.
  const signedIn = useToken() !== null
  return (
    <ConfigProvider theme={theme}>
      <Routes>
        <Route path="/login" element={signedIn ? <Navigate to="/" replace /> : <SignInPage />} />
        <Route element={signedIn ? <Outlet /> : <Navigate to="/login" replace />}>
          <Route index element={<TenantsPage />} />
          <Route path="tenants/:tenantId" element={<TenantPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </ConfigProvider>
  )
}
