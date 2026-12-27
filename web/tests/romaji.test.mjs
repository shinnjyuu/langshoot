import test from 'node:test'
import { readFileSync } from 'node:fs'
import assert from 'node:assert/strict'
import { toHiragana, finishReading, alignReading } from '../.test-build/romaji.js'

for (const [input, expected] of Object.entries({
  toushuu: 'とうしゅう',
  naigashiro: 'ないがしろ',
  todokooru: 'とどこおる',
  sasshin: 'さっしん',
  ucchari: 'うっちゃり',
  matcha: 'まっちゃ',
  kitte: 'きって',
  gakkoU: 'がっこう',
  zasshi: 'ざっし',
  ippai: 'いっぱい',
  nn: 'ん',
  "n'": 'ん',
  kanji: 'かんじ',
  sanpo: 'さんぽ',
  sampo: 'さんぽ',
  kannji: 'かんじ',
  konnichiwa: 'こんにちわ',
  "shin'you": 'しんよう',
  nyuu: 'にゅう',
  keiei: 'けいえい',
  'ko-hi-': 'こーひー',
  'ltu xtu ltsu xtsu': 'っ っ っ っ',
  'kya sha sya cha tya ja jya zya fa фа': 'きゃ しゃ しゃ ちゃ ちゃ じゃ じゃ じゃ ふぁ ふぁ',
  'ti chi tu tsu si shi hu fu zi ji di du dzu': 'ち ち つ つ し し ふ ふ じ じ ぢ づ づ',
  かな: 'かな',
  カナ: 'かな',
  ｶﾞｯｺｳ: 'がっこう',
  とうshuU: 'とうしゅう',
}))
  test(input, () => assert.equal(finishReading(input), expected))

test('live conversion preserves incomplete syllables and kana', () => {
  assert.equal(toHiragana('sasshin'), 'さっしn')
  assert.equal(toHiragana('とうsh'), 'とうsh')
  assert.equal(toHiragana('かなカナ'), 'かなカナ')
  assert.equal(toHiragana('nn'), 'ん')
})

test('diff aligns missing, extra and substituted kana', () => {
  assert.deepEqual(alignReading('さしん', 'さっしん'), [
    ['さ', 'さ'],
    ['', 'っ'],
    ['し', 'し'],
    ['ん', 'ん'],
  ])
  assert.deepEqual(alignReading('かんじ', 'かじ'), [
    ['か', 'か'],
    ['ん', ''],
    ['じ', 'じ'],
  ])
  assert.deepEqual(alignReading('ご', 'こ'), [['ご', 'こ']])
})

test('every catalog kanji reading can be typed, including historical ぢ and づ', () => {
  const words = JSON.parse(readFileSync(new URL('../../server/data/ja-n1-vocab.json', import.meta.url)))
  for (const { category, romaji, reading } of words) {
    if (category !== 'kanji_reading') continue
    // Hepburn folds ぢ/づ into ji/zu. The drill distinguishes them with di/du.
    const spelling = reading.includes('ぢ')
      ? romaji.replace('ji', 'di')
      : reading.includes('づ')
        ? romaji.replace('zu', 'du')
        : romaji
    assert.equal(finishReading(toHiragana(spelling)), reading, spelling)
  }
})
