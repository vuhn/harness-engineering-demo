import { Tag } from 'antd'
import type { User } from '../api/users'

export const userStatus = (status: User['status']) =>
  status === 'active' ? <Tag color="green">Active</Tag> : <Tag color="red">Deactivated</Tag>

export const platformAdmin = (is: boolean) => (is ? <Tag color="blue">Platform admin</Tag> : null)
