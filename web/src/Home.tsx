import { useEffect, useRef, useState } from 'react'
import { client } from './api'
import type { Track } from './catalog'
import { useI18n } from './i18n'
import { StageDemo } from './StageDemo'

export const repository = 'https://github.com/shinnjyuu/langshoot'

function Health() {
  const { tr } = useI18n()
  const [status, setStatus] = useState<{ version: string; track: Track } | null>()
  useEffect(() => {
    let stopped = false
    let timer: number
    async function check() {
      try {
        const { version, tracks } = await client()<{ version: string; tracks: Track[] }>('health')
        const track = tracks.find((t) => t.id === 'ja-jlpt-n1')
        if (!track) throw new Error()
        if (!stopped) setStatus({ version, track })
      } catch {
        if (!stopped) setStatus(null)
      }
      if (!stopped) timer = window.setTimeout(check, 30000)
    }
    check()
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [])
  return (
    <span className={'health' + (status ? '' : ' off')} role="status">
      <i />
      {status ? (
        <>
          {tr('实例在线', 'Online', '稼働中')} · v{status.version} · {status.track.vocab_count.toLocaleString('en')}{' '}
          {tr('词', 'words', '語')} / {status.track.grammar_count} {tr('语法', 'patterns', '文型')}
        </>
      ) : status === null ? (
        tr('实例暂不可用', 'Instance unavailable', '接続できません')
      ) : (
        'Langshoot · JLPT N1'
      )}
    </span>
  )
}

export function Home() {
  const { tr } = useI18n()
  const main = useRef<HTMLElement>(null)
  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting) continue
          entry.target.classList.add('in')
          observer.unobserve(entry.target)
        }
      },
      { threshold: 0.15 }
    )
    main.current!.querySelectorAll<HTMLElement>('.rv').forEach((el, i) => {
      if (i < 6) el.style.transitionDelay = i * 70 + 'ms'
      observer.observe(el)
    })
    return () => observer.disconnect()
  }, [])
  const steps = [
    [
      tr('读音狙击', 'Reading Shoot', '読みの練習'),
      tr(
        '看汉字，盲打读音。错一个促音，逐字对照就能看清。',
        'Type a reading from memory. A kana comparison pinpoints even a missing っ.',
        '漢字を見て読みを入力。小さな「っ」の抜けも一文字ずつ確認できます。'
      ),
    ],
    [
      tr('熟词即斩', 'Rapid Screen', '単語の仕分け'),
      tr(
        '一键斩掉熟词，留下犹豫的假名词。语法墙按语义分组，方便对照接续和语气。',
        'Retire familiar words with one key. Compare related patterns and usage on the Grammar Wall.',
        '覚えた単語はキーひとつで卒業。文法一覧では意味の近い文型の接続や語感を比べられます。'
      ),
    ],
    [
      tr('盲区重刷', 'Blind Spots', '弱点の復習'),
      tr(
        '错题自动入池，按间隔重刷。读音连续命中三次即可毕业。',
        'Misses return at spaced intervals. Get a reading right three times in a row to retire it.',
        '間違えた項目は時間を空けて復習。読みは3回連続で正解すると卒業です。'
      ),
    ],
  ]
  return (
    <>
      <main ref={main}>
        <section className="hero">
          <div className="copy">
            <div className="rv">
              <Health />
            </div>
            <h1 className="rv">
              {tr('识字，|盲打，|即斩。', 'Read,|Type,|Master.', '見て、|打って、|即斬。')
                .split('|')
                .map((line) => (
                  <span key={line}>{line}</span>
                ))}
            </h1>
            <p className="lede rv">
              {tr(
                '给日语进阶者的 N1 训练台。盲打读音，一键斩掉熟词，把时间留给读不准的汉字和拿不稳的语气。',
                'JLPT N1 practice for advanced learners. Type readings from memory, retire familiar words in one keystroke, and revisit tricky readings and shifts in register.',
                '上級者のための日本語 N1 練習台。読みを自力で打ち込み、覚えた語は一打で卒業。迷う読みや表現の使い分けに集中できます。'
              )}
            </p>
            <a className="cta rv" href="/app">
              {tr('进入训练台', 'Open Practice', '練習を始める')}
              <svg className="ico" viewBox="0 0 24 24" aria-hidden="true">
                <path d="M4 12h16m-7-7 7 7-7 7" />
              </svg>
            </a>
            <p className="caption rv">
              日本語 · JLPT N1 ·{' '}
              {tr(
                '2,178 汉字读音 · 181 假名副词 · 210 句型',
                '2,178 kanji readings · 181 kana adverbs · 210 patterns',
                '漢字の読み 2,178 語 · かな副詞 181 語 · 210 文型'
              )}
            </p>
          </div>
          <StageDemo />
        </section>
        <ol className="steps">
          {steps.map(([title, description], i) => (
            <li className="rv" key={i}>
              <span className="n">0{i + 1}</span>
              <h2>{title}</h2>
              <p>{description}</p>
            </li>
          ))}
        </ol>
      </main>
      <footer className="foot">
        <span>Langshoot · MIT</span>
        <a href={repository}>github.com/shinnjyuu/langshoot</a>
      </footer>
    </>
  )
}
