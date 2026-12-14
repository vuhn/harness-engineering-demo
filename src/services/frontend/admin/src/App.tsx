import { ConfigProvider } from 'antd'
import { Navigate, Route, Routes } from 'react-router'
import { AdminLayout } from './layout/AdminLayout'
import { HomePage } from './pages/HomePage'
import { theme } from './theme'

export function App() {
  return (
    <ConfigProvider theme={theme}>
      <Routes>
        <Route element={<AdminLayout />}>
          <Route index element={<HomePage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </ConfigProvider>
  )
}
