import { useState } from 'react'
import { ApiError } from './api'
import { entry, type Item } from './catalog'
import { useI18n } from './i18n'
import { Status, useStudy } from './study'

interface Insight {
  cached: boolean
  insight: {
    headline: string
    points: { label: string; detail: string }[]
    examples: { jp: string; reading: string; translation: string }[]
  }
}
type Mode = 'kanji_chain' | 'nuance' | 'acg_examples'

export function AIAssistant({ item, wrong }: { item: Item; wrong?: string }) {
  const { locale } = useI18n()
  return <Drawer key={locale} item={item} wrong={wrong} />
}

function Drawer({ item, wrong }: { item: Item; wrong?: string }) {
  const { locale, tr } = useI18n()
  const { call, dashboard } = useStudy()
  const [response, setResponse] = useState<Insight>()
  const [mode, setMode] = useState<Mode>()
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<unknown>()
  const labels = {
    kanji_chain: tr('音读规律串联', 'Kanji readings', '音読みのつながり'),
    nuance: tr('易混深度辨析', 'Compare usage', '使い分け'),
    acg_examples: tr('游戏台词风例句', 'Game dialogue', 'ゲーム風の例文'),
  }
  const modes: Mode[] = ['nuance', 'acg_examples']
  if (item.vocab?.category === 'kanji_reading') modes.unshift('kanji_chain')
  const unset = !dashboard.ai_configured || (error instanceof ApiError && error.code === 'API_KEY_UNSET')
  async function ask(next: Mode, refresh = false) {
    if (pending) return
    if (!refresh && mode === next) return setMode(undefined)
    setMode(next)
    if (unset) return
    setPending(true)
    setError(undefined)
    if (!refresh) setResponse(undefined)
    try {
      setResponse(
        await call<Insight>('ai/assist', 'POST', {
          item_id: entry(item).id,
          mode: next,
          wrong_answer: wrong ?? '',
          locale,
          refresh,
        })
      )
    } catch (error) {
      setError(error)
    } finally {
      setPending(false)
    }
  }
  const insight = response?.insight
  return (
    <div className="assistant">
      <div className="row">
        <span className="caption">AI</span>
        {modes.map((m) => (
          <button
            key={m}
            className={mode === m ? 'cbtn solid' : 'cbtn'}
            aria-expanded={mode === m}
            disabled={pending}
            onClick={() => ask(m)}
          >
            {labels[m]}
          </button>
        ))}
      </div>
      {mode && (
        <aside className="drawer" aria-live="polite">
          {unset ? (
            <p>
              {tr(
                '管理员尚未在 /console 配置 DeepSeek API Key。',
                'Your administrator has yet to set a DeepSeek API key in /console.',
                '管理者による /console での DeepSeek API キーの設定が必要です。'
              )}
            </p>
          ) : (
            <>
              {pending && <p className="caption">deepseek-flash · {tr('生成中…', 'Generating…', '生成中…')}</p>}
              <Status error={error} />
              {insight && (
                <>
                  <h4>
                    {insight.headline}{' '}
                    {response.cached && <span className="lock">{tr('缓存', 'Cached', 'キャッシュ')}</span>}
                  </h4>
                  {insight.points.map((point, i) => (
                    <p key={i}>
                      <b>{point.label}</b>　{point.detail}
                    </p>
                  ))}
                  {insight.examples.map((ex, i) => (
                    <blockquote key={i}>
                      <span lang="ja">{ex.jp}</span>
                      <small lang="ja">{ex.reading}</small>
                      {ex.translation}
                    </blockquote>
                  ))}
                </>
              )}
              {!pending && (
                <button className="cbtn" onClick={() => ask(mode, true)}>
                  {tr('重新生成', 'Regenerate', '再生成')}
                </button>
              )}
            </>
          )}
        </aside>
      )}
    </div>
  )
}
