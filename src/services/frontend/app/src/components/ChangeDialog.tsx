import { Alert, Modal } from 'antd'
import { useState, type ReactNode } from 'react'
import { explain } from './explain'

interface Props {
  title: string
  okText: string
  danger?: boolean
  okDisabled?: boolean
  /** Shown when the caller may not, and when the error says nothing of its own. */
  forbidden: string
  failed: string
  /** Does the change; undefined when what was typed is not ready. */
  change: () => Promise<(() => Promise<unknown>) | undefined>
  /**
   * tried: a change was sent. Even one that failed may have been kept (a lost
   * answer), so the list is read again.
   */
  onClose: (tried: boolean) => void
  /** A form gets submit, to send on Enter too. */
  children: ReactNode | ((submit: () => void) => ReactNode)
}

/** A dialog that changes something. A refusal is shown and keeps what was typed. */
export function ChangeDialog({ title, okText, danger, okDisabled, forbidden, failed, change, onClose, children }: Props) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [tried, setTried] = useState(false)

  const submit = async () => {
    if (busy) return
    const send = await change()
    if (!send) return
    setBusy(true)
    setTried(true)
    setError('')
    try {
      await send()
    } catch (e) {
      setError(explain(e, forbidden, failed))
      setBusy(false)
      return
    }
    onClose(true)
  }

  // While the request runs the dialog stays, so that its answer is not lost.
  return (
    <Modal
      open
      title={title}
      okText={okText}
      okButtonProps={{ danger, disabled: okDisabled }}
      onOk={submit}
      onCancel={() => onClose(tried)}
      confirmLoading={busy}
      cancelButtonProps={{ disabled: busy }}
      closable={!busy}
      keyboard={!busy}
      mask={{ closable: false }}
    >
      {error && <Alert type="error" showIcon title={error} className="form-alert" />}
      {typeof children === 'function' ? children(submit) : children}
    </Modal>
  )
}
