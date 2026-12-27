import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { message, type Client } from './api'
import { entry, type Action, type Attempt, type Dashboard, type Item } from './catalog'
import { useI18n } from './i18n'

export const Study = createContext<{
  call: Client
  dashboard: Dashboard
  refresh: () => void
} | null>(null)

export function useStudy() {
  const study = useContext(Study)
  if (!study) throw new Error('Study context missing')
  return study
}

// Keep the current page mounted on refresh, discard stale responses on filter changes.
export function useQuery<T>(call: Client, path: string) {
  const [revision, setRevision] = useState(0)
  const [result, setResult] = useState<{ path: string; revision: number; data?: T; error?: unknown }>()
  const refresh = useCallback(() => setRevision((n) => n + 1), [])
  useEffect(() => {
    if (!path) return
    let active = true
    call<T>(path).then(
      (data) => {
        if (active) setResult({ path, revision, data })
      },
      (error) => {
        if (active) setResult({ path, revision, error })
      }
    )
    return () => {
      active = false
    }
  }, [call, path, revision])
  return { ...(result?.path === path ? result : {}), refresh }
}

export function useAttempt(item: Item) {
  const { call, refresh } = useStudy()
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<unknown>()
  async function attempt(
    action: Action,
    done: (result: Attempt) => void,
    extra?: {
      answer?: string
      auto_master?: boolean
      star_only?: boolean
    }
  ) {
    if (pending) return
    setPending(true)
    setError(undefined)
    try {
      const result = await call<Attempt>('study/attempt', 'POST', { item_id: entry(item).id, action, ...extra })
      refresh()
      done(result)
    } catch (error) {
      setError(error)
    } finally {
      setPending(false)
    }
  }
  return { attempt, pending, error }
}

export function Status({ error, retry }: { error?: unknown; retry?: () => void }) {
  const { locale, t, tr } = useI18n()
  if (!error) return retry ? <p className="caption">{tr('加载中…', 'Loading…', '読み込み中…')}</p> : null
  return (
    <p className="c-msg" role="alert">
      {message(error, locale)}{' '}
      {retry && (
        <button className="cbtn" onClick={retry}>
          {t.admin.retry}
        </button>
      )}
    </p>
  )
}

export function Chip({ active, onClick, children }: { active: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button className={active ? 'cbtn solid' : 'cbtn'} aria-pressed={active} onClick={onClick}>
      {children}
    </button>
  )
}

export function useLabels() {
  const { tr } = useI18n()
  return {
    all: tr('全部', 'All', 'すべて'),
    unseen: tr('未见', 'Unseen', '未学習'),
    seen: tr('已见', 'Seen', '学習中'),
    mastered: tr('已斩', 'Mastered', '習得済み'),
    blind_spot: tr('盲区', 'Blind spots', '弱点'),
    due: tr('到期', 'Due', '復習日'),
    master: tr('立即斩掉', 'Master now', '今すぐ習得済みに'),
    blind: tr('标入盲区', 'Mark blind', '弱点に追加'),
    reset: tr('重置', 'Reset', 'リセット'),
    next: tr('下一词', 'Next', '次へ'),
    grammar: tr('语法', 'Grammar', '文法'),
    remaining: tr('剩余', 'Remaining', '残り'),
    empty: tr('暂无符合条件的条目', 'No matching items', '該当する項目はありません'),
  }
}

export function Note({ item }: { item: Item }) {
  const { call } = useStudy()
  const { tr, t } = useI18n()
  const [value, setValue] = useState(item.progress.note)
  const [saved, setSaved] = useState(item.progress.note)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<unknown>()
  const label = tr('个人笔记', 'Personal note', '自分用メモ')
  return (
    <>
      <form
        className="row note"
        onSubmit={async (e) => {
          e.preventDefault()
          if (pending) return
          setPending(true)
          setError(undefined)
          try {
            const result = await call<{ note: string }>('study/note', 'PUT', {
              item_id: entry(item).id,
              note: value,
            })
            setSaved(result.note)
          } catch (error) {
            setError(error)
          } finally {
            setPending(false)
          }
        }}
      >
        <input
          className="kin"
          aria-label={label}
          placeholder={label + '…'}
          maxLength={500}
          value={value}
          onChange={(e) => setValue(e.target.value)}
        />
        <button className="cbtn" disabled={pending || value === saved}>
          {value === saved && saved ? t.ds.saved : t.ds.save}
        </button>
      </form>
      <Status error={error} />
    </>
  )
}
