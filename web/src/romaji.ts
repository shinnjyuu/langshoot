const syllables: Record<string, string> = {
  ya: 'や',
  yu: 'ゆ',
  yo: 'よ',
  ye: 'いぇ',
  wa: 'わ',
  wi: 'うぃ',
  we: 'うぇ',
  wo: 'を',
  shi: 'し',
  chi: 'ち',
  tsu: 'つ',
  ji: 'じ',
  fu: 'ふ',
  dzu: 'づ',
  dji: 'ぢ',
  xtu: 'っ',
  ltu: 'っ',
  xtsu: 'っ',
  ltsu: 'っ',
  xwa: 'ゎ',
  lwa: 'ゎ',
  '-': 'ー',
  фа: 'ふぁ',
}
for (const [prefix, row] of Object.entries({
  '': 'あいうえお',
  k: 'かきくけこ',
  s: 'さしすせそ',
  t: 'たちつてと',
  n: 'なにぬねの',
  h: 'はひふへほ',
  m: 'まみむめも',
  r: 'らりるれろ',
  g: 'がぎぐげご',
  z: 'ざじずぜぞ',
  d: 'だぢづでど',
  b: 'ばびぶべぼ',
  p: 'ぱぴぷぺぽ',
  x: 'ぁぃぅぇぉ',
  l: 'ぁぃぅぇぉ',
  f: 'ふぁ ふぃ ふ ふぇ ふぉ',
  v: 'ゔぁ ゔぃ ゔ ゔぇ ゔぉ',
  ts: 'つぁ つぃ つ つぇ つぉ',
  th: 'てゃ てぃ てゅ てぇ てょ',
  dh: 'でゃ でぃ でゅ でぇ でょ',
  kw: 'くぁ くぃ くぅ くぇ くぉ',
  gw: 'ぐぁ ぐぃ ぐぅ ぐぇ ぐぉ',
})) {
  const kana = row.includes(' ') ? row.split(' ') : [...row]
  kana.forEach((c, i) => {
    syllables[prefix + 'aiueo'[i]] = c
  })
}
for (const [prefix, base] of Object.entries({
  ky: 'き',
  gy: 'ぎ',
  sh: 'し',
  sy: 'し',
  j: 'じ',
  jy: 'じ',
  zy: 'じ',
  ch: 'ち',
  ty: 'ち',
  cy: 'ち',
  dy: 'ぢ',
  ny: 'に',
  hy: 'ひ',
  by: 'び',
  py: 'ぴ',
  my: 'み',
  ry: 'り',
  fy: 'ふ',
  vy: 'ゔ',
  xy: '',
  ly: '',
})) {
  for (const [vowel, small] of Object.entries({ a: 'ゃ', u: 'ゅ', e: 'ぇ', o: 'ょ' })) {
    syllables[prefix + vowel] = base + small
  }
}

// Keep unfinished syllables visible. Look ahead across nn so both konnichi and
// kannji work, without requiring an extra keystroke for a word-final n.
export function toHiragana(input: string, finalize = false) {
  const s = input.normalize('NFKC').toLowerCase().replaceAll('’', "'")
  let out = ''
  for (let i = 0; i < s.length;) {
    const c = s[i],
      next = s[i + 1]
    if (c === 'n') {
      if (next === "'" || (next === 'n' && !/[aiueoy]/.test(s[i + 2] || ''))) {
        out += 'ん'
        i += 2
        continue
      }
      if ((!next && finalize) || (next && !/[aiueoy]/.test(next))) {
        out += 'ん'
        i++
        continue
      }
    }
    if (c === 'm' && /[bp]/.test(next || '')) {
      out += 'ん'
      i++
      continue
    }
    if ((c === next && /[bcdfghjklmpqrstvwxyz]/.test(c)) || s.startsWith('tch', i)) {
      out += 'っ'
      i++
      continue
    }
    let size = Math.min(4, s.length - i)
    while (size > 1 && !syllables[s.slice(i, i + size)]) size--
    out += syllables[s.slice(i, i + size)] ?? c
    i += size
  }
  return out
}

export function finishReading(input: string) {
  return toHiragana(input.trim(), true).replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 96))
}

// Align insertions and omissions so a single missing っ doesn't mark the entire suffix wrong.
export function alignReading(answer: string, expected: string) {
  const a = [...answer],
    b = [...expected]
  const cost = Array.from({ length: a.length + 1 }, (_, i) => Array.from({ length: b.length + 1 }, (_, j) => i + j))
  for (let i = 1; i <= a.length; i++) {
    for (let j = 1; j <= b.length; j++) {
      cost[i][j] = Math.min(
        cost[i - 1][j] + 1,
        cost[i][j - 1] + 1,
        cost[i - 1][j - 1] + Number(a[i - 1] !== b[j - 1])
      )
    }
  }
  const pairs: [string, string][] = []
  let i = a.length,
    j = b.length
  while (i || j) {
    if (i && j && cost[i][j] === cost[i - 1][j - 1] + Number(a[i - 1] !== b[j - 1])) pairs.push([a[--i], b[--j]])
    else if (i && cost[i][j] === cost[i - 1][j] + 1) pairs.push([a[--i], ''])
    else pairs.push(['', b[--j]])
  }
  return pairs.reverse()
}
