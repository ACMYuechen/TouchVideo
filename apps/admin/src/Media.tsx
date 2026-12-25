import { useContext, useEffect, useState } from 'react'
import { Film, LoaderCircle, VideoOff } from 'lucide-react'
import { Auth } from './auth'
import { media } from './api'

export function Media({ id, kind }: { id: string; kind: 'cover' | 'playback' }) {
  const { token, accessLost } = useContext(Auth)
  const [url, setUrl] = useState<string>()
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    let source: string | undefined
    // Native video elements cannot supply a Bearer header. Keep a local URL
    // for just the selected clip, and release it when leaving the record.
    media(token, id, kind, controller.signal).then(blob => {
      if (controller.signal.aborted) return
      source = URL.createObjectURL(blob)
      setUrl(source)
    }).catch(error => {
      if (!controller.signal.aborted && !accessLost(error)) setFailed(true)
    })
    return () => {
      controller.abort()
      if (source) URL.revokeObjectURL(source)
    }
  }, [token, id, kind, accessLost])

  if (kind === 'cover') return url && !failed ? <img src={url} alt="" onError={() => setFailed(true)} /> : <Film />
  if (failed) return <div className="placeholder"><VideoOff />无法播放，请刷新作品</div>
  if (!url) return <div className="placeholder"><LoaderCircle className="spin" />正在加载成片</div>
  return <video src={url} controls playsInline controlsList="nodownload" onError={() => setFailed(true)} />
}
