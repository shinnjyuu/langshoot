import { useEffect, useState } from 'react'
import type { Client } from './api'
import { traps, type Dashboard, type Trap } from './catalog'
import { useI18n } from './i18n'
import { Practice, BlindSpots } from './Practice'
import { Reference } from './Reference'
import { useTraps } from './Reading'
import { Study, Status, useLabels, useQuery } from './study'

export function StudyApp({ call }: { call: Client }) {
  const me = useQuery<{ username: string }>(call, 'auth/me')
  const { data, error, refresh } = useQuery<Dashboard>(call, me.data ? 'study/dashboard?track=ja-jlpt-n1' : '')
  const { tr } = useI18n()
  const labels = useLabels()
  const names = useTraps()
  const [tab, setTab] = useState(0)
  const [trap, setTrap] = useState<Trap | ''>('')
  useEffect(() => {
    window.addEventListener('focus', refresh)
    const timer = setInterval(refresh, 60000)
    return () => {
      window.removeEventListener('focus', refresh)
      clearInterval(timer)
    }
  }, [refresh])
  if (!data)
    return (
      <main className="workspace">
        <Status error={me.error || error} retry={me.error ? me.refresh : refresh} />
      </main>
    )
  const { stats, track, trap_blind_counts } = data
  const tabs = [
    tr('读音狙击', 'Reading Shoot', '読みの練習'),
    tr('极速筛查', 'Rapid Screen', '高速仕分け'),
    tr('语法速查墙', 'Grammar Wall', '文法一覧'),
    tr('盲区池', 'Blind Spots', '弱点リスト'),
    tr('词库检索', 'Lexicon', '単語検索'),
  ]
  return (
    <Study.Provider value={{ call, dashboard: data, refresh }}>
      <main className="workspace">
        <div className="c-stat">
          <span className="badge">{track.title}</span>
          <span>
            {labels.mastered} <b>{stats.mastered_total}</b>
          </span>
          <span>
            {labels.blind_spot} <b>{stats.blind_total}</b>　<i className={stats.blind_due ? 'dot' : 'dot hollow'} />
            {labels.due} <b>{stats.blind_due}</b>
          </span>
          <span>
            {tr('汉字读音', 'Kanji', '漢字')}{' '}
            <b>
              {stats.kanji_mastered} / {stats.kanji_total}
            </b>
          </span>
          <span>
            {tr('假名词汇', 'Kana', 'かな語彙')}{' '}
            <b>
              {stats.kana_mastered} / {stats.kana_total}
            </b>
          </span>
          <span>
            {labels.grammar}{' '}
            <b>
              {stats.grammar_mastered} / {stats.grammar_total}
            </b>
          </span>
        </div>
        <div className="row radar">
          <span className="caption">{tr('读音盲区', 'Reading traps', '苦手な読み')}</span>
          {traps.map((k) => (
            <button
              className="cbtn"
              key={k}
              onClick={() => {
                setTrap(k)
                setTab(0)
              }}
            >
              {names[k]} <b>{trap_blind_counts[k]}</b>
            </button>
          ))}
        </div>
        <nav className="tabs" aria-label={tr('训练模式', 'Practice modes', '練習モード')}>
          {tabs.map((name, i) => (
            <button key={i} aria-current={tab === i ? 'page' : undefined} onClick={() => setTab(i)}>
              <span>0{i + 1}</span>
              {name}
            </button>
          ))}
        </nav>
        {tab < 2 ? (
          <Practice rapid={tab === 1} trap={trap} setTrap={setTrap} />
        ) : tab === 3 ? (
          <BlindSpots />
        ) : (
          <Reference key={tab} grammar={tab === 2} />
        )}
      </main>
    </Study.Provider>
  )
}
