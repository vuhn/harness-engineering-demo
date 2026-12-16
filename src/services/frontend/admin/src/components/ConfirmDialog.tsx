import { Alert, Input, Modal } from 'antd'
import { useState, type ReactNode } from 'react'

interface Props {
  title: string
  okText: string
  /** What happens when confirmed. */
  children: ReactNode
  /** The text that must be typed before the action can be confirmed. */
  typed?: { label: string; value: string }
  /** Does the action. Its text says why it failed; '' when it did not. */
  onConfirm: (typed: string) => Promise<string>
  onClose: () => void
}

/** Asks before a destructive action. A refusal is shown and the dialog stays. */
export function ConfirmDialog({ title, okText, children, typed, onConfirm, onClose }: Props) {
  const [text, setText] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const confirm = async () => {
    setBusy(true)
    setError('')
    const failed = await onConfirm(text)
    if (failed) {
      setError(failed)
      setBusy(false)
      return
    }
    onClose()
  }

  return (
    <Modal
      open
      title={title}
      okText={okText}
      okButtonProps={{ danger: true, disabled: typed !== undefined && text !== typed.value }}
      onOk={confirm}
      onCancel={onClose}
      confirmLoading={busy}
      cancelButtonProps={{ disabled: busy }}
      closable={!busy}
      keyboard={!busy}
      mask={{ closable: false }}
    >
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      {children}
      {typed && <Input aria-label={typed.label} value={text} onChange={(e) => setText(e.target.value)} autoComplete="off" />}
    </Modal>
  )
}
