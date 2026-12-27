import { useCallback, useEffect, useMemo, useState } from 'react'
import { adminAPI, message, type Client, type Overview } from './api'
import { DeepSeek } from './DeepSeek'
import { Users } from './Users'
import { useI18n } from './i18n'

export function Console({ call }: { call: Client }) {
  const api = useMemo(() => adminAPI(call), [call])
  const [overview, setOverview] = useState<Overview>()
  const { t, locale, tr } = useI18n()
  const [error, setError] = useState<unknown>()

  const refresh = useCallback(async () => {
    try {
      setOverview(await api.overview())
      setError(undefined)
    } catch (error) {
      setError(error)
    }
  }, [api])

  useEffect(() => {
    refresh()
    window.addEventListener('focus', refresh)
    return () => window.removeEventListener('focus', refresh)
  }, [refresh])

  return (
    <main className="c-wrap">
      {!!error && (
        <div className="c-msg" role="alert">
          {message(error, locale)}{' '}
          <button className="cbtn" onClick={refresh}>
            {t.admin.retry}
          </button>
        </div>
      )}
      {overview && (
        <>
          <div className="c-stat">
            <span>
              <i className="dot" />
              {t.admin.running}
            </span>
            <span>
              {t.admin.version} <b>v{overview.version}</b>
            </span>
            <span>
              {t.admin.users} <b>{overview.users_count}</b>
            </span>
            <span>
              {tr('词汇 / 语法', 'Words / Grammar', '語彙 / 文法')}{' '}
              <b>
                {overview.catalog.vocab_count} / {overview.catalog.grammar_count}
              </b>
            </span>
            <span>
              {tr('累计已斩', 'Mastered', '習得済み')} <b>{overview.mastered_total}</b>
            </span>
            <span>
              {tr('盲区', 'Blind spots', '弱点')} <b>{overview.blind_spot_total}</b>
            </span>
          </div>
          <DeepSeek
            api={api}
            info={overview.deepseek}
            onSave={(key) => setOverview((prev) => prev && { ...prev, deepseek: { ...prev.deepseek, ...key } })}
          />
          <Users api={api} users={overview.users} refresh={refresh} />
        </>
      )}
    </main>
  )
}
