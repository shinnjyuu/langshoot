import { useEffect, useRef, useState } from 'react'
import { AIAssistant } from './AIAssistant'
import { entry, traps, type Attempt, type Item, type Queue, type Trap } from './catalog'
import { useI18n } from './i18n'
import { Diff, ReadingInput, useTraps } from './Reading'
import { Details, ItemCard, Pager } from './Reference'
import { Chip, Note, Status, useAttempt, useLabels, useQuery, useStudy } from './study'

interface PracticeProps {
  rapid: boolean
  trap: Trap | ''
  setTrap: (trap: Trap | '') => void
}

export function Practice({ rapid, trap, setTrap }: PracticeProps) {
  const { tr } = useI18n()
  const labels = useLabels()
  const names = useTraps()
  const {
    call,
    dashboard: { track },
  } = useStudy()
  const [category, setCategory] = useState('kana_adverb')
  const [auto, setAuto] = useState(false)
  const [expand, setExpand] = useState(false)
  const categories = {
    kana_adverb:
      tr('纯假名副词·拟态词', 'Kana adverbs & mimetics', 'かな副詞・擬態語') + ' (' + track.kana_adverb_count + ')',
    katakana_loan: tr('片假名外来语', 'Loanwords', '外来語') + ' (' + track.katakana_loan_count + ')',
    all_kana:
      tr('全部假名词', 'All kana', 'かな語すべて') +
      ' (' +
      (track.katakana_loan_count + track.kana_adverb_count) +
      ')',
  }
  const path = rapid ? 'rapid_screen&category=' + category : 'reading_shoot&trap=' + trap
  const { data, error, refresh, revision } = useQuery<Queue>(call, 'study/queue?mode=' + path)
  return (
    <>
      <div className="filters row">
        {rapid ? (
          Object.entries(categories).map(([key, name]) => (
            <Chip key={key} active={category === key} onClick={() => setCategory(key)}>
              {name}
            </Chip>
          ))
        ) : (
          <>
            <Chip active={!trap} onClick={() => setTrap('')}>
              {labels.all}
            </Chip>
            {traps.map((k) => (
              <Chip key={k} active={k === trap} onClick={() => setTrap(k)}>
                {names[k]}
              </Chip>
            ))}
          </>
        )}
        <label className="toggle">
          <input
            type="checkbox"
            checked={rapid ? expand : auto}
            onChange={(e) => (rapid ? setExpand(e.target.checked) : setAuto(e.target.checked))}
          />
          {rapid
            ? tr('默认展开释义', 'Show meaning by default', '常に意味を表示')
            : tr('答对即斩', 'Auto-Master', '正解で即習得')}
        </label>
      </div>
      {!data ? (
        <Status error={error} retry={refresh} />
      ) : !data.items.length ? (
        <div className="row center">
          <span className="caption">
            {tr('暂时没有可练习的条目', 'Nothing to practice right now', '今は練習できる項目がありません')}
          </span>
          <button className="cbtn" onClick={refresh}>
            {tr('刷新', 'Refresh', '更新')}
          </button>
        </div>
      ) : (
        <Deck key={path + revision} queue={data} auto={auto} expand={expand} finish={refresh} />
      )}
    </>
  )
}

export function BlindSpots() {
  const { tr } = useI18n()
  const labels = useLabels()
  const { call } = useStudy()
  const [filter, setFilter] = useState('all')
  const [drill, setDrill] = useState(false)
  const [page, setPage] = useState(0)
  const size = 50
  const filters = {
    all: tr('全部盲区', 'All blind spots', '弱点すべて'),
    due: tr('到期必刷', 'Due', '復習日が来た項目'),
    vocab: tr('仅词汇', 'Vocabulary', '単語のみ'),
    grammar: tr('仅语法', 'Grammar', '文法のみ'),
  }
  const query = (filter === 'due' ? 'due_only=1' : 'kind=' + filter) + '&limit=' + size + '&offset=' + page * size
  const { data, error, refresh } = useQuery<Queue>(call, 'study/queue?mode=blind_spots&' + query)
  useEffect(() => {
    if (data && page && !data.items.length) setPage(page - 1)
  }, [data, page])
  function finish() {
    setDrill(false)
    refresh()
  }
  return (
    <>
      <div className="row filters">
        {Object.entries(filters).map(([k, name]) => (
          <Chip
            key={k}
            active={k === filter}
            onClick={() => {
              setPage(0)
              setFilter(k)
              if (drill) finish()
            }}
          >
            {name}
          </Chip>
        ))}
        {data && data.total_remaining > 0 && (
          <>
            <span className="caption">{data.total_remaining}</span>
            <button className="cbtn solid" onClick={() => (drill ? finish() : setDrill(true))}>
              {drill
                ? tr('返回列表', 'Back to list', '一覧に戻る')
                : tr('开始遮答案重刷', 'Re-drill blind spots', '答えを隠して復習')}
            </button>
            {!drill && <Pager page={page} size={size} total={data.total_remaining} change={setPage} />}
          </>
        )}
      </div>
      {!data ? (
        <Status error={error} retry={refresh} />
      ) : !data.items.length ? (
        <p className="caption">{labels.empty}</p>
      ) : drill ? (
        <Deck queue={data} drill finish={finish} />
      ) : (
        <div className="grid">
          {data.items.map((item) => (
            <ItemCard blind key={entry(item).id} item={item} refresh={refresh} />
          ))}
        </div>
      )}
    </>
  )
}

interface DeckProps {
  queue: Queue
  auto?: boolean
  expand?: boolean
  drill?: boolean
  finish: () => void
}

function Deck({ queue, auto, expand, drill, finish }: DeckProps) {
  const labels = useLabels()
  const [index, setIndex] = useState(0)
  const [retired, setRetired] = useState(0)
  const item = queue.items[index]
  function next(mastered: boolean) {
    if (mastered) setRetired((n) => n + 1)
    setIndex(index + 1)
    if (index + 1 === queue.items.length) finish()
  }
  if (!item) return <Status retry={finish} />
  return (
    <section className="deck">
      <div className="meta">
        <span>{item.vocab?.pos ?? labels.grammar}</span>
        {item.progress.state === 'blind_spot' && (
          <span className="badge">
            {item.progress.due ? labels.due + ' · ' : ''}
            {labels.blind_spot} {item.progress.streak}/3
          </span>
        )}
        <span>
          {drill
            ? index + 1 + ' / ' + queue.items.length
            : labels.remaining + ' ' + (queue.total_remaining - retired)}
        </span>
      </div>
      <Round key={entry(item).id} item={item} auto={auto} expand={expand} drill={drill} next={next} />
    </section>
  )
}

interface RoundProps extends Pick<DeckProps, 'auto' | 'expand' | 'drill'> {
  item: Item
  next: (mastered: boolean) => void
}

function Round({ item, auto, expand, drill, next }: RoundProps) {
  const { tr } = useI18n()
  const labels = useLabels()
  const { attempt, pending, error } = useAttempt(item)
  const [result, setResult] = useState<Attempt>()
  const [flipped, setFlipped] = useState<boolean>()
  useEffect(() => setFlipped(undefined), [expand])
  const reading = item.vocab?.category === 'kanji_reading'
  const round = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!reading) round.current?.focus({ preventScroll: true })
  }, [reading])
  const visible = flipped ?? expand
  const target = item.vocab?.surface ?? item.grammar?.pattern
  const mastered = result?.progress.state === 'mastered'
  const master = () => attempt('master', () => next(true))
  function blind() {
    attempt('blind', (r) => {
      if (result || (drill && !reading)) next(false)
      else setResult(r)
    })
  }
  const known = () => attempt('known', () => next(false))
  const actions = [
    { key: '1', text: drill ? labels.master : tr('熟词即斩', 'Master', '習得済み'), run: master },
    {
      key: '2',
      text: drill ? tr('答对推进', 'Got it', '正解') : tr('认识保留', 'Known', '覚えたが残す'),
      run: known,
    },
    { key: '3', text: drill ? tr('仍不熟', 'Still unsure', 'まだ苦手') : labels.blind, run: blind },
  ]
  const flip = () => setFlipped(!visible)
  const verdict = !result?.correct
    ? tr('已移入盲区', 'Saved to blind spots', '弱点に追加しました')
    : [
        '✓ ' + tr('命中', 'Hit', '正解'),
        mastered ? labels.mastered : result.progress.state === 'blind_spot' ? result.progress.streak + '/3' : '',
      ]
        .filter(Boolean)
        .join(' · ')
  useEffect(() => {
    function shortcut(e: KeyboardEvent) {
      if (
        e.defaultPrevented ||
        e.isComposing ||
        e.keyCode === 229 ||
        e.metaKey ||
        e.altKey ||
        e.ctrlKey ||
        e.repeat ||
        pending
      )
        return
      if (
        e.target instanceof HTMLElement &&
        e.target.closest('input:not([type=checkbox]),textarea,select,[contenteditable=true]')
      )
        return
      const key = e.key.toLowerCase()
      if (
        e.target instanceof HTMLElement &&
        e.target.closest('button,a,input[type=checkbox]') &&
        (key === 'enter' || key === ' ')
      )
        return
      let run: (() => void) | undefined
      if (result) {
        if (key === 'enter') run = () => next(mastered)
        if (key === 'm' && !mastered) run = master
        if (key === 'b' && result.correct) run = blind
      } else if (!reading) {
        if (key === ' ') run = flip
        else if (!drill || visible) run = actions.find((a) => a.key === key)?.run
      }
      if (run) {
        e.preventDefault()
        run()
      }
    }
    window.addEventListener('keydown', shortcut)
    return () => window.removeEventListener('keydown', shortcut)
  })
  return (
    <div className="round" ref={round} tabIndex={-1}>
      {!result && (reading || !visible) && (
        <h1 lang="ja" className="target">
          {target}
        </h1>
      )}
      {result ? (
        <>
          <div role="status">
            <span className="badge">{verdict}</span>
            {reading && !result.correct && <Diff answer={result.submitted} expected={result.expected} />}
            <Details item={item} />
          </div>
          <div className="row center">
            <button className="cbtn solid" disabled={pending} onClick={() => next(mastered)}>
              <kbd>Enter</kbd>
              {labels.next}
            </button>
            {!mastered && (
              <button className="cbtn" disabled={pending} onClick={master}>
                <kbd>M</kbd>
                {labels.master}
              </button>
            )}
            {result.correct && (
              <button className="cbtn" disabled={pending} onClick={blind}>
                <kbd>B</kbd>
                {labels.blind}
              </button>
            )}
          </div>
          {!result.correct && (
            <>
              <Note item={item} />
              <AIAssistant item={item} wrong={result.submitted} />
            </>
          )}
        </>
      ) : reading ? (
        <>
          <ReadingInput
            pending={pending}
            submit={(answer) => attempt('answer', setResult, { answer, auto_master: !!auto && !drill })}
          />
          <div className="row center">
            <button className="cbtn" disabled={pending} onClick={blind}>
              {tr('不会，直接看答案', 'Skip / mark blind', 'わからない・答えを見る')}
            </button>
            {drill && (
              <button className="cbtn" disabled={pending} onClick={master}>
                {labels.master}
              </button>
            )}
          </div>
        </>
      ) : (
        <>
          {visible && <Details item={item} />}
          <button className="cbtn text" onClick={flip}>
            <kbd>Space</kbd>
            {visible ? tr('隐藏释义', 'Hide meaning', '意味を隠す') : tr('显示答案', 'Reveal', '答えを見る')}
          </button>
          {(!drill || visible) && (
            <div className="row center">
              {actions.map((a) => (
                <button
                  key={a.key}
                  className={a.key === '1' ? 'cbtn solid' : 'cbtn'}
                  onClick={a.run}
                  disabled={pending}
                >
                  <kbd>{a.key}</kbd>
                  {a.text}
                </button>
              ))}
            </div>
          )}
        </>
      )}
      <Status error={error} />
    </div>
  )
}
