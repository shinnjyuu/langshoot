import { useRef } from 'react'
import type { Trap, Vocab } from './catalog'
import { useI18n } from './i18n'
import { alignReading, finishReading, toHiragana } from './romaji'

export function useTraps() {
  const { tr } = useI18n()
  return {
    long_vowel: tr('长音', 'Long vowels', '長音'),
    geminate: tr('促音', 'Double consonants', '促音'),
    voiced: tr('浊音·连浊', 'Voicing', '濁音・連濁'),
    okurigana: tr('送假名训读', 'Okurigana', '送り仮名'),
  }
}

export function Tags({ tags }: { tags: Trap[] }) {
  const labels = useTraps()
  return (
    <>
      {tags.map((tag) => (
        <span key={tag} className="lock">
          {labels[tag]}
        </span>
      ))}
    </>
  )
}

export function Spelling({ word }: { word: Vocab }) {
  const { tr } = useI18n()
  return (
    <div className="caption">
      {word.romaji}
      {word.reading.includes('ぢ') && ' · di → ぢ'}
      {word.reading.includes('づ') && ' · du → づ'}
      {!!word.alt_readings.length && ' · ' + tr('另读', 'Also', '別の読み') + ' ' + word.alt_readings.join(' / ')}
    </div>
  )
}

interface InputProps {
  submit: (answer: string) => void
  placeholder?: string
  pending?: boolean
  autoFocus?: boolean
}

export function ReadingInput({ submit, placeholder, pending, autoFocus = true }: InputProps) {
  const { tr } = useI18n()
  const field = useRef<HTMLInputElement>(null)
  const composing = useRef(false)
  const imeEnter = useRef(false)
  const previous = useRef({ raw: '', display: '' })

  function convert(input: HTMLInputElement) {
    const { value, selectionStart } = input
    const cursor = selectionStart ?? value.length
    const { raw, display } = previous.current
    // Retain ambiguous nn only for an uninterrupted run. Edits and IME commits
    // operate on the visible kana, so backspace removes one displayed character.
    const source =
      value.startsWith(display) && cursor === value.length
        ? raw + value.slice(display.length)
        : value.slice(0, cursor)
    const prefix = toHiragana(source)
    const suffix = value.slice(cursor)
    const converted = prefix + suffix
    previous.current = { raw: source + suffix, display: converted }
    if (converted !== value) {
      input.value = converted
      input.setSelectionRange(prefix.length, prefix.length)
    }
  }
  return (
    <form
      className="reading-field"
      onSubmit={(e) => {
        e.preventDefault()
        if (pending || composing.current || imeEnter.current) return
        const answer = finishReading(field.current!.value)
        if (answer) submit(answer)
      }}
    >
      <input
        ref={field}
        autoFocus={autoFocus}
        aria-label={tr('读音', 'Reading', '読み')}
        lang="ja"
        placeholder={placeholder ?? tr('输入罗马音或假名…', 'Type romaji or kana…', 'ローマ字・かなで入力…')}
        autoCapitalize="none"
        autoComplete="off"
        autoCorrect="off"
        spellCheck={false}
        readOnly={pending}
        maxLength={128}
        enterKeyHint="go"
        required
        onCompositionStart={() => {
          composing.current = true
        }}
        onCompositionEnd={(e) => {
          composing.current = false
          convert(e.currentTarget)
        }}
        onInput={(e) => {
          if (!composing.current && !(e.nativeEvent as InputEvent).isComposing) convert(e.currentTarget)
        }}
        onKeyDown={(e) => {
          if (e.key !== 'Enter') return
          imeEnter.current = e.nativeEvent.isComposing || composing.current || e.keyCode === 229
          if (imeEnter.current) {
            e.stopPropagation()
            // Let the OS commit. Some browsers dispatch submit just after compositionend.
            setTimeout(() => {
              imeEnter.current = false
            }, 0)
          }
        }}
      />
      <button disabled={pending} aria-label={tr('提交', 'Submit', '解答する')}>
        <svg className="ico" viewBox="0 0 24 24" aria-hidden="true">
          <path d="M20 5v10H4m6-6-6 6 6 6" />
        </svg>
      </button>
    </form>
  )
}

export function Diff({ answer, expected }: { answer: string; expected: string }) {
  const { tr } = useI18n()
  const pairs = alignReading(answer, expected)
  return (
    <div className="diff">
      {pairs.map(([a, b], i) => (
        <span key={i} className={a === b ? '' : 'miss'}>
          <i>{a || '·'}</i>
          <i>{b || '·'}</i>
        </span>
      ))}
      <span className="caption">
        <i>{tr('作答', 'Yours', '解答')}</i>
        <i>{tr('正解', 'Key', '正解')}</i>
      </span>
    </div>
  )
}
