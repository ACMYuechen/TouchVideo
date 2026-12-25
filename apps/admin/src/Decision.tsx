import { useContext, useEffect, useRef, useState, type FormEvent } from 'react'
import { Auth } from './auth'
import { ApiError, message, review, type Action, type Video } from './api'

const labels = { approve: '通过审核', reject: '拒绝审核', take_down: '下架作品' }

type Props = {
  video: Video
  action: Action
  cancel: () => void
  refresh: (notice: string) => void
}

export function Decision({ video, action, cancel, refresh }: Props) {
  const { token, accessLost } = useContext(Auth)
  const dialog = useRef<HTMLDialogElement>(null)
  const [reason, setReason] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const approve = action === 'approve'
  const length = Array.from(reason.trim()).length
  const valid = approve || (length > 0 && length <= 200)

  useEffect(() => {
    const node = dialog.current!
    node.showModal()
    return () => node.close()
  }, [])

  async function submit(event: FormEvent) {
    event.preventDefault()
    if (busy || !valid) return
    setBusy(true)
    try {
      await review(token, video.id, action, reason.trim())
      refresh('作品 #' + video.id + ({ approve: ' 已发布', reject: ' 已拒绝', take_down: ' 已下架' })[action])
    } catch (e) {
      if (!dialog.current || accessLost(e)) return
      if (e instanceof ApiError && ['VIDEO_STATE_CHANGED', 'VIDEO_NOT_FOUND'].includes(e.code)) {
        refresh('作品状态已改变，请核对最新列表。')
        return
      }
      setError(message(e))
      setBusy(false)
    }
  }

  return <dialog aria-labelledby="decision" ref={dialog} onCancel={e => {
    e.preventDefault()
    if (!busy) cancel()
  }}>
    <form onSubmit={submit}>
      <h2 id="decision">{labels[action]}？</h2>
      <p>作品 #{video.id} · {video.description || '无描述'}</p>
      {approve ? <p>确认后，{video.school_name}的用户可以观看此作品。</p> : <>
        <label htmlFor="reason">{action === 'reject' ? '拒绝' : '下架'}原因</label>
        <textarea id="reason" rows={4} value={reason} required disabled={busy}
          placeholder="请填写具体原因，作者将看到这段说明" onChange={e => setReason(e.target.value)} />
        <small className={length > 200 ? 'over' : ''}>{length} / 200</small>
      </>}
      {error && <p role="alert">{error}</p>}
      <div className="actions">
        <button type="button" onClick={cancel} disabled={busy}>取消</button>
        <button className={approve ? 'primary' : 'danger'} disabled={busy || !valid}>
          {busy ? '正在提交…' : '确认' + ({ approve: '通过', reject: '拒绝', take_down: '下架' })[action]}
        </button>
      </div>
    </form>
  </dialog>
}
