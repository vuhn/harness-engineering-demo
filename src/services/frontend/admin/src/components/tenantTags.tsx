import { Tag } from 'antd'
import type { Tenant } from '../api/tenants'

export const tenantStatus = (status: Tenant['status']) =>
  status === 'active' ? <Tag color="green">Active</Tag> : <Tag color="orange">Suspended</Tag>
