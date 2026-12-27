import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react'
import { createRoot } from 'react-dom/client'
import { client, message, type Session } from './api'
import { Console } from './Console'
import { Home, repository } from './Home'
import { StudyApp } from './StudyApp'
import { I18nProvider, useI18n, type Locale } from './i18n'
import './console.css'
import './portal.css'
import './study.css'

const page = location.pathname.split('/')[1]
const admin = page === 'console'
const learner = page === 'app'
const sessionKey = admin ? 'langshoot.admin' : 'langshoot.user'
const storage = () => (admin ? sessionStorage : localStorage)

function Login({ enter }: { enter: (session: Session) => void }) {
  const { t, locale, tr } = useI18n()
  const [error, setError] = useState<unknown>()
  const [pending, setPending] = useState(false)
  async function login(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending) return
    const data = Object.fromEntries(new FormData(event.currentTarget))
    setPending(true)
    setError(undefined)
    try {
      if (admin) enter(await client()<Session>('admin/login', 'POST', data))
      else {
        const { token, user } = await client()<{ token: string; user: { username: string } }>(
          'auth/login',
          'POST',
          data
        )
        enter({ token, username: user.username })
      }
    } catch (error) {
      setError(error)
    } finally {
      setPending(false)
    }
  }
  return (
    <main className="c-login">
      <form className="box" onSubmit={login}>
        <h2>{admin ? t.admin.login : tr('学习账号登录', 'Learner sign in', '学習者ログイン')}</h2>
        {!admin && (
          <p className="caption">
            {tr(
              '学习账号由实例管理员在 /console 创建。',
              'Your administrator creates learner accounts in /console.',
              '学習アカウントは管理者が /console で作成します。'
            )}
          </p>
        )}
        <div className="f">
          <label htmlFor="username">{t.admin.username}</label>
          <input id="username" name="username" autoComplete="username" required />
        </div>
        <div className="f">
          <label htmlFor="password">{t.admin.password}</label>
          <input id="password" name="password" type="password" autoComplete="current-password" required />
        </div>
        <button className="go2" disabled={pending}>
          {admin ? t.admin.enter : t.nav.login}
        </button>
        <div className="msg" role="alert">
          {error ? message(error, locale) : ''}
        </div>
      </form>
    </main>
  )
}

function App() {
  const { t, locale, setLocale, tr } = useI18n()
  const [session, setSession] = useState<Session | undefined>(() => {
    try {
      const saved = JSON.parse(storage().getItem(sessionKey) || 'null')
      if (saved?.token && saved.username) return saved
    } catch {
      /* Use memory only. */
    }
  })
  const logout = useCallback(() => {
    try {
      storage().removeItem(sessionKey)
    } catch {
      /* Storage may be disabled. */
    }
    setSession(undefined)
  }, [])
  const call = useMemo(() => client(session, logout), [session, logout])
  const [scrolled, setScrolled] = useState(window.scrollY > 4)
  const [menu, setMenu] = useState(false)
  const practice = tr('训练台', 'Practice', '練習台')
  useEffect(() => {
    document.documentElement.lang = locale === 'zh' ? 'zh-CN' : locale
    document.title = 'Langshoot' + (admin ? ' — ' + t.nav.console : learner ? ' — ' + practice : '')
  }, [locale, practice, t])
  useEffect(() => {
    const update = () => setScrolled(window.scrollY > 4)
    window.addEventListener('scroll', update, { passive: true })
    return () => window.removeEventListener('scroll', update)
  }, [])
  return (
    <>
      <header className={scrolled ? 'top scrolled' : 'top'}>
        <nav
          aria-label={t.nav.aria}
          onKeyDown={(e) => {
            if (e.key === 'Escape') setMenu(false)
          }}
        >
          <a className="c-mark" href="/">
            <img src="/logo-mark.svg" width="28" height="28" alt="" />
            <b>Langshoot</b>
          </a>
          <div id="links" className={menu ? 'links open' : 'links'}>
            <a href="/" aria-current={!learner && !admin ? 'page' : undefined}>
              {t.nav.home}
            </a>
            <a href="/app" aria-current={learner ? 'page' : undefined}>
              {practice}
            </a>
            <a href="/console" aria-current={admin ? 'page' : undefined}>
              {t.nav.console}
            </a>
            <a href={repository} target="_blank" rel="noreferrer">
              GitHub
            </a>
          </div>
          <select
            className="lang-sel"
            aria-label={t.nav.language}
            value={locale}
            onChange={(e) => setLocale(e.target.value as Locale)}
          >
            <option value="zh" lang="zh-CN">
              中文
            </option>
            <option value="en" lang="en">
              EN
            </option>
            <option value="ja" lang="ja">
              日本語
            </option>
          </select>
          {learner || admin ? (
            session ? (
              <div className="c-user">
                <span title={session.username}>{session.username}</span>
                <button onClick={logout}>{t.nav.logout}</button>
              </div>
            ) : (
              learner && (
                <a className="pill" href="/app">
                  {t.nav.login}
                </a>
              )
            )
          ) : (
            <a className="pill" href="/app">
              {tr('进入训练台', 'Open Practice', '練習を始める')}
            </a>
          )}
          <button
            className="menu"
            aria-label={t.nav.aria}
            aria-expanded={menu}
            aria-controls="links"
            onClick={() => setMenu(!menu)}
          >
            <svg className="ico" viewBox="0 0 24 24">
              <path d={menu ? 'M5 5L19 19M19 5L5 19' : 'M2 7H22M2 16H22'} />
            </svg>
          </button>
        </nav>
      </header>
      {!learner && !admin ? (
        <Home />
      ) : !session ? (
        <Login
          enter={(value) => {
            try {
              storage().setItem(sessionKey, JSON.stringify(value))
            } catch {
              /* Use memory only. */
            }
            setSession(value)
          }}
        />
      ) : admin ? (
        <Console call={call} />
      ) : (
        <StudyApp call={call} />
      )}
    </>
  )
}

createRoot(document.getElementById('root')!).render(
  <I18nProvider>
    <App />
  </I18nProvider>
)
