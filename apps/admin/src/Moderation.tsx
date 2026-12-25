import { useContext, useEffect, useState } from 'react'
import {
  Check, ChevronLeft, ChevronRight, CircleCheck, CircleX, Clock3, EyeOff, Film,
  Inbox, LockKeyhole, RefreshCw, School, UserRound, X,
} from 'lucide-react'
import { Auth } from './auth'
import { list, message, type Action, type Page, type Status, type Video } from './api'
import { Media } from './Media'
import { Decision } from './Decision'

const states = {
  pending_review: { label: '待审核', icon: Clock3 },
  published: { label: '已发布', icon: CircleCheck },
  review_rejected: { label: '已拒绝', icon: CircleX },
  taken_down: { label: '已下架', icon: EyeOff },
}

const visible = (v: Video) => v.status === 'pending_review' || v.status === 'published'
const school = (v: Video) => v.school_name || v.school_id + '（已停用）'
const title = (v: Video) => v.description || '作品 #' + v.id
const time = (v: Video) => new Date(v.submitted_at * 1000).toLocaleString('zh-CN', {
  month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false,
})

function duration(v: Video) {
  const seconds = Math.ceil(v.duration_ms / 1000)
  return Math.floor(seconds / 60) + ':' + String(seconds % 60).padStart(2, '0')
}

function Detail({ video, refresh }: { video: Video; refresh: (text: string) => void }) {
  const [action, setAction] = useState<Action>()
  return <section className="detail panel">
    <div className="panel-heading">
      <h2>{visible(video) ? '作品预览' : '处理结果'}</h2>
      <span className={'badge ' + video.status}>{states[video.status].label}</span>
    </div>
    {visible(video) && <div className="player"><Media kind="playback" id={video.id} /></div>}
    <div className="information">
      <h3>{title(video)}</h3>
      <div className="facts">
        <span><School />{school(video)}</span>
        <span><UserRound />作者 #{video.author_id}</span>
        <span><Clock3 />{time(video)} 提交</span>
        <span><Film />作品 #{video.id}</span>
      </div>
    </div>
    {visible(video) ? <div className="actions">
      {video.status === 'pending_review' ? <>
        <button className="warning" onClick={() => setAction('reject')}><X />拒绝</button>
        <button className="primary" disabled={!video.school_name} onClick={() => setAction('approve')}><Check />通过审核</button>
      </> : <button className="warning" onClick={() => setAction('take_down')}><EyeOff />下架作品</button>}
    </div> : <div className="reason">
      <h3>{video.status === 'taken_down' ? '下架原因' : '拒绝原因'}</h3>
      <p>{video.review_reason}</p>
      <span><LockKeyhole />此状态下后台不可预览</span>
    </div>}
    {action && <Decision action={action} video={video} cancel={() => setAction(undefined)} refresh={refresh} />}
  </section>
}

export function Moderation() {
  const { token, accessLost } = useContext(Auth)
  const [status, setStatus] = useState<Status>('pending_review')
  const [cursors, setCursors] = useState([''])
  const [page, setPage] = useState<Page>()
  const [selected, select] = useState<Video>()
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const loading = !page && !error

  function navigate(stack: string[], tab = status, text = '') {
    setPage(undefined)
    select(undefined)
    setError('')
    setNotice(text)
    setStatus(tab)
    setCursors(stack)
  }

  useEffect(() => {
    const controller = new AbortController()
    list(token, status, cursors.at(-1)!, controller.signal).then(result => {
      if (controller.signal.aborted) return
      if (!result.items.length && cursors.length > 1) {
        setCursors(cursors.slice(0, -1))
        return
      }
      setPage(result)
      select(result.items[0])
    }).catch(e => {
      if (!controller.signal.aborted && !accessLost(e)) setError(message(e))
    })
    return () => controller.abort()
  }, [token, status, cursors, accessLost])

  return <main className="workspace">
    <div className="heading">
      <h1>视频审核</h1>
      <button disabled={loading} onClick={() => navigate([''])}><RefreshCw className={loading ? 'spin' : ''} />刷新</button>
    </div>
    <nav aria-label="审核状态">
      {(Object.keys(states) as Status[]).map(tab => {
        const { icon: Icon, label } = states[tab]
        return <button key={tab} aria-pressed={tab === status} onClick={() => navigate([''], tab)}>
          <Icon />{label}
        </button>
      })}
    </nav>
    {notice && <div className="notice" role="status">
      {notice}<button className="icon" aria-label="关闭提示" onClick={() => setNotice('')}><X /></button>
    </div>}
    {page && selected ? <div className="columns">
      <section className="queue panel">
        <div className="panel-heading">
          <h2>作品列表</h2><span>本页 {page.items.length} 条</span>
        </div>
        <div className="rows">
          {page.items.map(video => <button key={video.id} className="row" aria-pressed={video.id === selected.id}
            onClick={() => select(video)}>
            <span className="cover">
              {visible(video) ? <Media kind="cover" id={video.id} /> : <LockKeyhole />}
              <small>{duration(video)}</small>
            </span>
            <span className="summary">
              <strong>{title(video)}</strong>
              <span>{school(video)} · 作者 #{video.author_id}</span>
              <small>#{video.id}　{time(video)}</small>
            </span>
            <ChevronRight />
          </button>)}
        </div>
        <div className="pages">
          <button aria-label="上一页" disabled={cursors.length === 1} onClick={() => navigate(cursors.slice(0, -1))}><ChevronLeft /></button>
          第 {cursors.length} 页
          <button aria-label="下一页" disabled={!page.next_cursor} onClick={() => navigate([...cursors, page.next_cursor])}><ChevronRight /></button>
        </div>
      </section>
      <Detail key={selected.id} video={selected} refresh={text => navigate([...cursors], status, text)} />
    </div> : <section className="empty panel">
      <Inbox size={40} />
      {error ? <><p role="alert">{error}</p><button onClick={() => navigate([...cursors])}>重试</button></> :
        <h2>{loading ? '正在加载作品…' : '暂无' + states[status].label + '作品'}</h2>}
    </section>}
  </main>
}
