// Build the illustrations from a public CLI excerpt and the recorded evaluation.
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const files = new URL('.', import.meta.url)
const W = 960
const H = 528
const serif = 'Source Han Serif SC,Georgia,serif'
const sans = 'Helvetica Neue,Source Han Serif SC,sans-serif'
const mono = 'Maple Mono NF,Menlo,monospace'
const escape = (str) => String(str).replace(/[&<>"]/g, (c) =>
  ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])
const label = (str, x, y, size, ink, opts = {}) => {
  const { font = sans, weight = 400, anchor = 'start', tracking = 0 } = opts
  return `<text x="${x}" y="${y}" font-family="${font}" font-size="${size}" font-weight="${weight}" text-anchor="${anchor}" letter-spacing="${tracking}" fill="${ink}">${escape(str)}</text>`
}
const rule = (x, y, to, color) => `<path d="M${x} ${y}H${to}" stroke="${color}"/>`

const themes = {
  light: {
    paper: '#f8f6f0', ink: '#202322', muted: '#525b63', pale: '#e9e5de',
    line: '#d4cfc5', accent: '#2939a8', code: '#263454', blue: '#3c51c6',
  },
  dark: {
    paper: '#141618', ink: '#efede6', muted: '#b5b9bd', pale: '#24282d',
    line: '#3e4247', accent: '#a9bcff', code: '#d4ddf1', blue: '#6b83f6',
  },
}

const words = {
  en: {
    codexLabel: 'CODEX    /    CLI RUN',
    codexTitle: 'Can SQLite read while it writes?',
    excerpt: 'FROM THE SQLITE DOCUMENTATION',
    answer: 'Readers and a writer can run at the same time. Only one writer at a time.',
    claudeLabel: 'CLAUDE CODE    /    RECORDED EVALUATION',
    claudeTitle: 'Five questions in one session',
    claudeRows: ['PostgreSQL lock timeout', 'Gallium’s melting point', 'curl connection timeout', 'Painters of five works', 'Euro winners and host'],
    context: 'TOKENS ADDED TO THE SESSION',
    final: 'Total context growth',
    once: (tokens) => `${tokens} tokens to load the skill once`,
    evidence: (facts) => `All ${facts} expected facts appeared`,
    report: 'Individual run from the published evaluation · Sonnet · 2027-01-01',
  },
  'zh-cn': {
    codexLabel: 'CODEX    /    命令实录',
    codexTitle: 'SQLite 写入时还能读吗？',
    excerpt: 'SQLITE 官方文档节选',
    answer: '读写可以并行，同一时刻只能有一个写入者。',
    claudeLabel: 'CLAUDE CODE    /    公开评测记录',
    claudeTitle: '一个会话连续问五题',
    claudeRows: ['PostgreSQL 锁超时', '镓的熔点', 'curl 连接超时', '五幅画的作者', '欧洲杯冠军与主办国'],
    context: '会话累计新增 TOKEN',
    final: '会话累计新增',
    once: (tokens) => `其中 ${tokens} token 用于一次加载 Skill`,
    evidence: (facts) => `回答包含全部 ${facts} 个预设事实`,
    report: '公开评测中的单次运行 · Sonnet · 2027-01-01',
  },
}

const transcript = readFileSync(new URL('sqlite-read.txt', files), 'utf8')
const readLines = [
  '$ soseek read https://sqlite.org/wal.html',
  "  --about 'can readers and a writer run at the same time",
  "  and how many writers can there be simultaneously'",
]
if (!transcript.includes(readLines.join(' ').replace(/ +/g, ' '))) {
  throw new Error('The displayed command must match the recorded SQLite command')
}
const extracts = ['writers and readers can run at the same time.', 'there can only be one writer at a time.']
for (const sentence of extracts) {
  if (!transcript.includes(sentence)) throw new Error(`Missing recorded excerpt: ${sentence}`)
}

const benchmark = JSON.parse(readFileSync(new URL('../../../evals/sessions-2027-01-01.json', files)))
const run = benchmark.sessions.find((r) => r.arm === 'soseek' && r.group === 0 && r.pass === 1)
const facts = run.steps.reduce((sum, step) => sum + step.facts, 0)
if (!run.steps.every((step) => step.facts === step.right)) {
  throw new Error('The displayed run must contain every expected fact')
}
const num = (n) => new Intl.NumberFormat('en-US').format(n)
const command = (step) => step.calls.map((c) => c === 'Skill' ? c :
  c.startsWith('soseek read ') ? 'read' : c.endsWith('--providers all') ? 'search --providers all' : 'search').join('   +   ')

const drop = (dx, dy, scale) => {
  const path = 'M70 4C97 1 125 16 137 41c13 29 3 59-16 78-21 21-54 28-79 15C17 122-1 93 2 63 5 32 35 9 70 4Z'
  return `<g transform="translate(${dx} ${dy}) scale(${scale})">
    <defs>
      <clipPath id="ink-clip"><path d="${path}"/></clipPath>
      <radialGradient id="ink-base" cx="26%" cy="12%" r="90%">
        <stop stop-color="#8a9eff"/><stop offset=".39" stop-color="#526ee7"/>
        <stop offset=".77" stop-color="#2e38ac"/><stop offset="1" stop-color="#252371"/>
      </radialGradient>
      <radialGradient id="ink-light" cx="73%" cy="78%" r="61%">
        <stop stop-color="#b9dcff"/><stop offset=".23" stop-color="#8dafff" stop-opacity=".94"/>
        <stop offset=".75" stop-color="#4668fa" stop-opacity=".13"/><stop offset="1" stop-color="#4668fa" stop-opacity="0"/>
      </radialGradient>
      <radialGradient id="ink-bloom" cx="18%" cy="90%" r="82%">
        <stop stop-color="#f4c2cc" stop-opacity=".93"/><stop offset=".56" stop-color="#7467db" stop-opacity=".24"/>
        <stop offset="1" stop-color="#5246c4" stop-opacity="0"/>
      </radialGradient>
      <filter id="grain"><feTurbulence type="fractalNoise" baseFrequency=".54" numOctaves="3" seed="7"/></filter>
      <filter id="ink-soft"><feGaussianBlur stdDeviation="4.7"/></filter>
    </defs>
    <path d="${path}" fill="url(#ink-base)"/>
    <g clip-path="url(#ink-clip)">
      <rect width="144" height="144" fill="url(#ink-light)"/>
      <rect width="144" height="144" fill="url(#ink-bloom)"/>
      <path d="M12 44c31-22 39-21 54-26M115 108c10-12 17-25 21-42" fill="none" stroke="#d1d8ff" stroke-width="7" stroke-opacity=".52" filter="url(#ink-soft)"/>
      <rect width="144" height="144" filter="url(#grain)" opacity=".11"/>
    </g>
    <path d="${path}" fill="none" stroke="#a8b8fa" stroke-opacity=".38" stroke-width="1.1"/>
    <text x="73" y="79" font-family="${mono}" fill="#121b53" text-anchor="middle" font-size="34" font-weight="600">S1</text>
  </g>`
}

const eyebrow = (text, theme) => label(text, 42, 48, 17, theme.muted,
  { font: mono, weight: 600, tracking: 1.45 })

function codex(language, theme) {
  const s = words[language]
  const zh = language === 'zh-cn'
  const titleSize = zh ? 53 : 55
  return `
    ${eyebrow(s.codexLabel, theme)}
    ${label(s.codexTitle, 42, 116, titleSize, theme.ink, { font: serif, weight: 600 })}
    ${rule(42, 145, 918, theme.line)}
    <path d="M42 169h876v100H42z" fill="${theme.pale}"/>
    <path d="M42 169h3v100h-3z" fill="${theme.blue}"/>
    ${readLines.map((s, i) => label(s, 60, 199 + 25 * i, 22, theme.code, { font: mono })).join('')}
    ${label(s.excerpt, 42, 310, 17, theme.muted, { weight: 600, tracking: 1.35 })}
    ${drop(787, 292, .87)}
    ${label('“… ' + extracts[0] + ' …', 42, 355, 28, theme.ink, { font: serif })}
    ${label('… ' + extracts[1] + '”', 42, 392, 28, theme.accent, { font: serif, weight: 600 })}
    ${label(s.answer, 42, 435, zh ? 24 : 23, theme.ink, { weight: 500 })}
    ${rule(42, 468, 918, theme.line)}
    ${label('S1   sqlite.org/wal.html#concurrency', 42, 502, 19, theme.code, { font: mono })}
    ${label('soseek 0.6.0', 918, 502, 19, theme.muted, { font: mono, anchor: 'end' })}
  `
}

function claude(language, theme) {
  const s = words[language]
  const zh = language === 'zh-cn'
  const steps = run.steps.map((step, i) => {
    const y = 206 + 50 * i
    return `
      ${label(String(i + 1).padStart(2, '0'), 42, y, 16, theme.accent, { font: mono })}
      ${label(s.claudeRows[i], 75, y, 19, theme.ink, { weight: 500 })}
      ${label(command(step), 330, y - 1, 15, theme.code, { font: mono })}
      ${label(num(step.context), 604, y, 19, theme.ink, { font: mono, anchor: 'end' })}
      ${rule(42, y + 18, 604, theme.line)}`
  }).join('')
  return `
    ${eyebrow(s.claudeLabel, theme)}
    ${label(s.claudeTitle, 42, 116, zh ? 53 : 55, theme.ink, { font: serif, weight: 600 })}
    ${rule(42, 145, 918, theme.line)}
    ${label(s.context, 604, 173, 13, theme.muted, { font: mono, anchor: 'end', tracking: .45 })}
    ${steps}
    <path d="M643 177V429" stroke="${theme.line}"/>
    ${label(num(run.context), 665, 284, 88, theme.accent, { font: serif, weight: 600 })}
    ${label(s.final, 676, 320, 20, theme.ink, { weight: 600 })}
    ${label(s.once(num(run.skill)), 676, 354, zh ? 15 : 16, theme.muted)}
    ${label(s.evidence(num(facts)), 676, 403, zh ? 16 : 17, theme.ink, { weight: 500 })}
    ${rule(42, 468, 918, theme.line)}
    ${label(s.report, 42, 502, 18, theme.muted)}
  `
}

for (const language of Object.keys(words)) {
  for (const [mode, theme] of Object.entries(themes)) {
    for (const [name, draw] of Object.entries({ codex, 'claude-code': claude })) {
      const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" xml:space="preserve"><title>${escape(words[language][name === 'codex' ? 'codexTitle' : 'claudeTitle'])}</title><rect width="${W}" height="${H}" fill="${theme.paper}"/>${draw(language, theme)}</svg>`
      const png = execFileSync('rsvg-convert', ['--zoom', '1.5'], { input: svg })
      const file = fileURLToPath(new URL(`${name}-${language}-${mode}.webp`, files))
      execFileSync('cwebp', ['-quiet', '-q', '92', '-m', '6', '-sharp_yuv', '-o', file, '--', '-'], { input: png })
    }
  }
}
