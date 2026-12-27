import { useEffect, useState } from 'react'
import { client } from './api'
import { meaning, type Vocab } from './catalog'
import { useI18n } from './i18n'
import { Diff, ReadingInput, Tags } from './Reading'
import { finishReading } from './romaji'
import fallback from './demo.json'

function Rings() {
  return (
    <svg viewBox="-220 -220 440 440" className="rings" aria-hidden="true">
      {[72, 120, 168, 210].map((r) => (
        <circle r={r} key={r} />
      ))}
      <path className="tick" d="M-220 0H220M0 -220V220" strokeDasharray="4 5" />
      {Array.from({ length: 72 }, (_, i) => (
        <path
          key={i}
          className="tick"
          d={i % 9 ? 'M0 205V210' : 'M0 196V216'}
          transform={'rotate(' + i * 5 + ')'}
        />
      ))}
    </svg>
  )
}

export function StageDemo() {
  const { tr, locale } = useI18n()
  const [items, setItems] = useState(fallback as Vocab[])
  const [idx, setIdx] = useState(0)
  const [started, setStarted] = useState(false)
  const [hint, setHint] = useState(false)
  const [answer, setAnswer] = useState('')
  useEffect(() => {
    client()<{ items: Vocab[] }>('demo')
      .then(({ items }) => {
        if (items.length === fallback.length) setItems(items)
      })
      .catch(() => {
        /* Keep the local demo when offline. */
      })
  }, [])
  const word = items[idx]
  const hit = [word.reading, ...word.alt_readings].some((r) => finishReading(r) === answer)
  function next() {
    setStarted(true)
    setAnswer('')
    setHint(false)
    setIdx((idx + 1) % items.length)
  }
  return (
    <div className="stage rv">
      <Rings />
      <section className="demo" aria-label={tr('试斩', 'Live demo', 'お試し')}>
        <div className="meta">
          <span>
            <b>01</b> READING SHOOT · LIVE DEMO
          </span>
          <span>
            {idx + 1} / {items.length}
          </span>
        </div>
        <div className="demo-target" lang="ja" key={idx}>
          <span>{word.surface}</span>
        </div>
        {answer ? (
          <div className="verdict" role="status">
            <div className="row center">
              <strong className="badge">
                {hit
                  ? tr('✓ MASTERED · 一击即斩', '✓ MASTERED', '✓ MASTERED · 一発正解')
                  : tr('再试一次', 'Try again', 'もう一度')}
              </strong>
              <Tags tags={word.traps} />
            </div>
            {hit ? (
              <p lang="ja">
                {word.reading} · {word.romaji}
              </p>
            ) : (
              <Diff answer={answer} expected={word.reading} />
            )}
            <p>{meaning(word, locale)}</p>
          </div>
        ) : (
          <>
            <ReadingInput
              key={idx}
              submit={(answer) => {
                setStarted(true)
                setAnswer(answer)
              }}
              autoFocus={started}
              placeholder={
                idx
                  ? undefined
                  : tr(
                      '输入罗马音如 toushuu 回车试斩…',
                      'Type toushuu and press Enter…',
                      'toushuu と入力して Enter…'
                    )
              }
            />
            <div className="demo-hint" aria-live="polite">
              {hint && word.reading + ' · ' + word.romaji}
            </div>
          </>
        )}
        <div className="demo-actions">
          <button className="cbtn" onClick={() => (answer ? setAnswer('') : setHint(!hint))}>
            {answer
              ? tr('重试', 'Retry', '再挑戦')
              : hint
                ? tr('隐藏提示', 'Hide hint', 'ヒントを隠す')
                : tr('提示', 'Hint', 'ヒント')}
          </button>
          <button className="cbtn" onClick={next}>
            {tr('换一词', 'Next word', '次の単語')} <span>→</span>
          </button>
        </div>
      </section>
    </div>
  )
}
