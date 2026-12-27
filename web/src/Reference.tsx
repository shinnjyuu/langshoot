import { useEffect, useState } from 'react'
import { AIAssistant } from './AIAssistant'
import { entry, meaning, type Item, type Results } from './catalog'
import { useI18n } from './i18n'
import { Spelling, Tags } from './Reading'
import { Chip, Note, Status, useAttempt, useLabels, useQuery, useStudy } from './study'
import { groupLabel, usage } from './usage'

export function Details({ item }: { item: Item }) {
  const { locale, tr } = useI18n()
  const { grammar: g, vocab: v } = item
  return (
    <div className="details">
      {v && (
        <>
          <h2 lang="ja">
            <ruby>
              {v.surface}
              <rt>{v.reading}</rt>
            </ruby>
          </h2>
          <Spelling word={v} />
          <p>{meaning(v, locale)}</p>
          <div className="row">
            <span className="caption">{v.pos}</span>
            <Tags tags={v.traps} />
          </div>
        </>
      )}
      {g && (
        <>
          <h2 lang="ja">{g.pattern}</h2>
          <div className="connection" lang="ja">
            <span>{tr('接续', 'Form', '接続')}</span>
            {g.connection}
          </div>
          <p>
            <b>{meaning(g, locale)}</b>
          </p>
          <p>{usage(g, locale)}</p>
          {g.examples.map((ex, i) => (
            <blockquote key={i}>
              <span lang="ja">{ex.jp}</span>
              {tr(ex.zh, ex.en, ex.zh + ' / ' + ex.en)}
            </blockquote>
          ))}
        </>
      )}
    </div>
  )
}

export function ItemCard({ item, refresh, blind = false }: { item: Item; refresh: () => void; blind?: boolean }) {
  const { locale, tr } = useI18n()
  const labels = useLabels()
  const { pending, error, attempt } = useAttempt(item)
  const { progress: p, grammar: g, vocab: v } = item
  const wrong = v && p.last_answer && ![v.reading, ...v.alt_readings].includes(p.last_answer) ? p.last_answer : ''
  return (
    <article className="item">
      <div className="row">
        {g && <span className="caption">{groupLabel(g.group, locale)}</span>}
        <span className={p.state === 'unseen' ? 'lock' : 'badge'}>
          {p.state === 'unseen' && g ? tr('未标', 'Unmarked', '未分類') : labels[p.state]}
        </span>
        {p.due && <span className="lock">{labels.due}</span>}
      </div>
      <Details item={item} />
      {blind && (
        <>
          <p className="caption">
            {tr('错误次数', 'Misses', '誤答数')} {p.wrong_count} · {tr('连对', 'Streak', '連続正解')} {p.streak}/3
            {wrong && ' · ' + tr('上次误答', 'Last miss', '前回の誤答') + ' ' + wrong}
          </p>
          <Note item={item} />
        </>
      )}
      <div className="row">
        {p.state !== 'blind_spot' && (
          <button
            className="cbtn"
            disabled={pending}
            onClick={() => attempt('blind', refresh, { star_only: true })}
          >
            ★ {labels.blind}
          </button>
        )}
        {p.state !== 'mastered' && (
          <button className="cbtn solid" disabled={pending} onClick={() => attempt('master', refresh)}>
            ✓ {labels.master}
          </button>
        )}
        {p.state !== 'unseen' && (
          <button className="cbtn" disabled={pending} onClick={() => attempt('reset', refresh)}>
            {blind ? tr('移出盲区并重置', 'Remove & reset', '弱点から外してリセット') : labels.reset}
          </button>
        )}
      </div>
      <Status error={error} />
      {(blind || g) && <AIAssistant item={item} wrong={wrong} />}
    </article>
  )
}

export function Pager({
  page,
  total,
  size,
  change,
}: {
  page: number
  total: number
  size: number
  change: (n: number) => void
}) {
  const { tr } = useI18n()
  if (total <= size) return null
  return (
    <div className="row pager">
      <button className="cbtn" disabled={!page} onClick={() => change(page - 1)}>
        ← {tr('上一页', 'Previous', '前へ')}
      </button>
      <span className="caption">
        {page + 1} / {Math.ceil(total / size)}
      </span>
      <button className="cbtn" disabled={(page + 1) * size >= total} onClick={() => change(page + 1)}>
        {tr('下一页', 'Next', '次へ')} →
      </button>
    </div>
  )
}

export function Reference({ grammar }: { grammar: boolean }) {
  const { call } = useStudy()
  const { tr, locale } = useI18n()
  const labels = useLabels()
  const [query, setQuery] = useState('')
  const [search, setSearch] = useState('')
  const [state, setState] = useState('all')
  const [group, setGroup] = useState('')
  const [groups, setGroups] = useState<Results['groups']>()
  const [page, setPage] = useState(0)
  const size = 30
  useEffect(() => {
    const timer = setTimeout(() => {
      setSearch(query)
      setPage(0)
    }, 180)
    return () => clearTimeout(timer)
  }, [query])
  const params = new URLSearchParams({ q: search, state, group })
  if (!grammar) {
    params.set('limit', String(size))
    params.set('offset', String(page * size))
  }
  const { data, error, refresh } = useQuery<Results>(
    call,
    'study/' + (grammar ? 'grammar' : 'vocab') + '?' + params
  )
  useEffect(() => {
    if (data?.groups) setGroups(data.groups)
    if (data && page && page * size >= data.total) setPage(page - 1)
  }, [data, page])
  const placeholder = grammar
    ? tr('搜索句型、接续或释义…', 'Search patterns, forms or meanings…', '文型・接続・意味で検索…')
    : tr(
        '搜索汉字、假名、罗马音或释义…',
        'Search kanji, kana, romaji or meanings…',
        '漢字・かな・ローマ字・意味で検索…'
      )
  return (
    <>
      <div className="filters">
        <input
          className="search"
          type="search"
          aria-label={placeholder}
          placeholder={placeholder}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        {grammar && (
          <div className="row">
            <Chip active={!group} onClick={() => setGroup('')}>
              {labels.all}
            </Chip>
            {groups?.map((g) => (
              <Chip key={g.name} active={group === g.name} onClick={() => setGroup(g.name)}>
                {groupLabel(g.name, locale)} {g.count}
              </Chip>
            ))}
          </div>
        )}
        <div className="row">
          {(['all', 'blind_spot', 'mastered', 'unseen', 'seen'] as const).map((k) =>
            grammar && k === 'seen' ? null : (
              <Chip
                key={k}
                active={state === k}
                onClick={() => {
                  setState(k)
                  setPage(0)
                }}
              >
                {grammar && k === 'unseen' ? tr('未标', 'Unmarked', '未分類') : labels[k]}
              </Chip>
            )
          )}
          <span className="caption">{data?.total}</span>
          {data && !grammar && <Pager page={page} total={data.total} size={size} change={setPage} />}
        </div>
      </div>
      {!data ? (
        <Status error={error} retry={refresh} />
      ) : !data.items.length ? (
        <p className="caption">{labels.empty}</p>
      ) : (
        <div className="grid">
          {data.items.map((item) => (
            <ItemCard key={entry(item).id} item={item} refresh={refresh} />
          ))}
        </div>
      )}
    </>
  )
}
