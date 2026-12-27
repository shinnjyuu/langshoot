import type { Locale } from './i18n'

export const traps = ['long_vowel', 'geminate', 'voiced', 'okurigana'] as const
export type Trap = (typeof traps)[number]
export interface Track {
  id: string
  title: string
  vocab_count: number
  kanji_reading_count: number
  kana_adverb_count: number
  katakana_loan_count: number
  grammar_count: number
}
export interface Dashboard {
  track: Track
  stats: {
    mastered_total: number
    blind_total: number
    blind_due: number
    kanji_mastered: number
    kanji_total: number
    kana_mastered: number
    kana_total: number
    grammar_mastered: number
    grammar_total: number
  }
  trap_blind_counts: Record<Trap, number>
  ai_configured: boolean
}
interface Gloss {
  id: string
  meaning_zh: string
  meaning_en: string
}
export function meaning(item: Gloss, locale: Locale) {
  if (locale === 'ja') return item.meaning_zh + ' / ' + item.meaning_en
  return locale === 'zh' ? item.meaning_zh : item.meaning_en
}
export interface Vocab extends Gloss {
  surface: string
  reading: string
  alt_readings: string[]
  romaji: string
  pos: string
  category: 'kanji_reading' | 'kana_adverb' | 'katakana_loan'
  traps: Trap[]
}
export interface Grammar extends Gloss {
  pattern: string
  group: string
  connection: string
  nuance: string
  examples: { jp: string; zh: string; en: string }[]
}
export interface Progress {
  state: 'unseen' | 'seen' | 'mastered' | 'blind_spot'
  wrong_count: number
  last_answer: string
  note: string
  streak: number
  due: boolean
}
export type Item = { progress: Progress } & ({ vocab: Vocab; grammar?: null } | { grammar: Grammar; vocab?: null })
export const entry = (item: Item) => item.vocab ?? item.grammar
export interface Attempt {
  correct: boolean
  submitted: string
  expected: string
  alt_readings: string[]
  progress: Progress
}
export type Action = 'answer' | 'known' | 'master' | 'blind' | 'reset'
export interface Queue {
  items: Item[]
  total_remaining: number
}
export interface Results {
  items: Item[]
  total: number
  groups?: { name: string; count: number }[]
}
