import { Form, Input } from 'antd'
import { ChangeDialog } from './ChangeDialog'

interface Props {
  title: string
  okText: string
  /** The name to start from. */
  name?: string
  forbidden: string
  failed: string
  onSave: (name: string) => Promise<unknown>
  onClose: (tried: boolean) => void
}

/** The form for the name of a new folder or of one that exists. */
export function FolderNameDialog({ name = '', onSave, ...dialog }: Props) {
  const [form] = Form.useForm<{ name: string }>()

  const change = async () => {
    try {
      const values = await form.validateFields()
      return () => onSave(values.name.trim())
    } catch {
      return undefined // the field says what is wrong
    }
  }

  return (
    <ChangeDialog {...dialog} change={change}>
      {(submit) => (
        <Form form={form} onFinish={submit} layout="vertical" requiredMark={false} initialValues={{ name }}>
          <Form.Item
            name="name"
            label="Name"
            rules={[
              {
                validator: async (_, value: string) => {
                  // api counts characters, not UTF-16 units
                  const length = [...value.trim()].length
                  if (length < 1 || length > 255) throw new Error('Enter a name of 1 to 255 characters.')
                },
              },
            ]}
          >
            <Input autoComplete="off" />
          </Form.Item>
        </Form>
      )}
    </ChangeDialog>
  )
}
