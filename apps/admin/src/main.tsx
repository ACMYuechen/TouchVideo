import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { createRoot } from 'react-dom/client'
import { ArrowRight, Eye, EyeOff, LogOut, Play, ShieldCheck } from 'lucide-react'
import { ApiError, login, logout, message, type Session } from './api'
import { Moderation } from './Moderation'
import { Auth } from './auth'
import './style.css'

function Brand() {
  return <div className="brand">
    <span className="logo"><Play size={19} fill="currentColor" strokeWidth={3} /></span>
    TouchVideo
  </div>
}

function Login({ notice, onLogin }: { notice: string; onLogin: (session: Session) => void }) {
  const [show, setShow] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    const fields = new FormData(event.currentTarget)
    setBusy(true)
    setError('')
    try {
      onLogin(await login(String(fields.get('email')).trim(), String(fields.get('password'))))
    } catch (e) {
      setError(message(e))
      setBusy(false)
    }
  }

  return <main className="login">
    <section className="login-card">
      <aside>
        <Brand />
        <div className="art" aria-hidden="true">
          <div className="frame"><div className="sun" /><div className="ridge" /><div className="lake" /></div>
          <div className="play"><Play size={42} strokeWidth={1} fill="currentColor" /></div>
          <div className="track"><i /></div>
        </div>
        <div className="tagline">校园视频 · 运营中心</div>
      </aside>
      <form onSubmit={submit}>
        <h1>登录审核后台</h1>
        <p>请使用已获得审核权限的账号</p>
        <label htmlFor="email">邮箱</label>
        <input id="email" name="email" type="email" autoComplete="username" required placeholder="请输入邮箱" />
        <label htmlFor="password">密码</label>
        <div className="password">
          <input id="password" name="password" type={show ? 'text' : 'password'} autoComplete="current-password" required placeholder="请输入密码" />
          <button type="button" className="icon" aria-label={show ? '隐藏密码' : '显示密码'} onClick={() => setShow(!show)}>
            {show ? <EyeOff /> : <Eye />}
          </button>
        </div>
        <button className="primary" disabled={busy}>{busy ? '登录中…' : '登录'} <ArrowRight /></button>
        {(error ?? notice) && <p role="alert">{error ?? notice}</p>}
      </form>
    </section>
  </main>
}

function App() {
  const [session, setSession] = useState<Session>()
  const [notice, setNotice] = useState('')

  const end = useCallback((reason = '') => {
    if (!session) return
    setSession(undefined)
    setNotice(reason)
    void logout(session.token).catch(() => {
      if (!reason) setNotice('本地已退出，服务端会话可能仍然有效。')
    })
  }, [session])

  const accessLost = useCallback((error: unknown) => {
    if (!(error instanceof ApiError) ||
        !['UNAUTHENTICATED', 'ACCOUNT_DISABLED', 'ADMIN_REQUIRED'].includes(error.code)) return false
    end(error.message)
    return true
  }, [end])

  useEffect(() => {
    if (!session) return
    const check = () => {
      if (Date.now() >= session.expires_at * 1000) end(message(new ApiError('UNAUTHENTICATED')))
    }
    const timer = window.setInterval(check, 1000)
    return () => clearInterval(timer)
  }, [session, end])

  if (!session) return <Login notice={notice} onLogin={setSession} />
  return <Auth.Provider value={{ token: session.token, accessLost }}>
    <header><div className="bar">
      <Brand /><span className="divider" /><span className="product">运营中心</span>
      <div className="account"><ShieldCheck /> <span>{session.user.email}</span></div>
      <button className="subtle" onClick={() => end()}><LogOut />退出</button>
    </div></header>
    <Moderation />
  </Auth.Provider>
}

createRoot(document.getElementById('root')!).render(<App />)
