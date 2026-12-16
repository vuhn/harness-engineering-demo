import { Select } from 'antd'
import { useCallback, useState } from 'react'
import { listUsers } from '../api/users'
import { useLoad } from './useLoad'

interface Props {
  /** Set by the form item around it. */
  id?: string
  value?: string
  onChange?: (userId: string) => void
}

/** Picks a user by searching usernames and display names. A deactivated user cannot be picked. */
export function UserPicker({ id, value, onChange }: Props) {
  const [query, setQuery] = useState('')
  const load = useCallback(() => listUsers(query, ''), [query])
  const { loading, data, error } = useLoad(load)

  return (
    <Select
      id={id}
      value={value}
      onChange={onChange}
      loading={loading}
      placeholder="Search by username or display name"
      showSearch={{ filterOption: false, onSearch: setQuery }}
      notFoundContent={error !== undefined ? 'Users could not be loaded.' : loading ? null : 'No users.'}
      options={data?.users.map((user) => ({
        value: user.id,
        label: `${user.display_name} (${user.username})${user.status === 'deactivated' ? ', deactivated' : ''}`,
        disabled: user.status === 'deactivated',
      }))}
    />
  )
}
