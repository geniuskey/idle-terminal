// Draws the Go program (compiled to WebAssembly) on canvases and wires up the page.
const $ = (s, el = document) => [...el.querySelectorAll(s)]
const body = document.body
const root = new URL(body.dataset.root, location.href)
const still = matchMedia('(prefers-reduced-motion: reduce)').matches
const lang = document.documentElement.lang === 'ko' ? 0 : 1
const FONT = '"JetBrains Mono",ui-monospace,Menlo,Consolas,"Apple SD Gothic Neo","Malgun Gothic","Noto Sans Mono CJK KR",monospace'
const BG = '#101218', FG = '#d4d7de', FRAME = 1000 / 20

const css = new Map()
const color = (v) => {
  let c = css.get(v)
  if (!c) { c = '#' + (v & 0xffffff).toString(16).padStart(6, '0'); if (css.size > 20000) css.clear(); css.set(v, c) }
  return c
}

// Box drawing as [up, right, down, left] strokes, so lines join across cells.
const BOX = { '─': 'rl', '│': 'ud', '┌': 'rd', '┐': 'dl', '└': 'ur', '┘': 'ul', '├': 'urd', '┤': 'udl', '┬': 'rdl', '┴': 'url', '┼': 'urdl', '╭': 'rd', '╮': 'dl', '╰': 'ur', '╯': 'ul', '⎿': 'ur' }

class Term {
  constructor(el) {
    this.el = el
    this.screen = el.querySelector('.screen')
    this.canvas = el.querySelector('canvas')
    this.g = this.canvas.getContext('2d', { alpha: false })
    this.level = +el.dataset.start
    this.want = this.level
    this.id = -1
    this.visible = false
    this.paused = still
    this.last = 0
    new ResizeObserver(() => this.fit()).observe(this.screen)
    new IntersectionObserver((e) => { this.visible = e.at(-1).isIntersecting }, { rootMargin: '80px' }).observe(el)
  }

  fit() {
    const w = this.screen.clientWidth, h = this.screen.clientHeight
    if (!w || !h) return
    const dpr = Math.min(3, devicePixelRatio || 1)
    const px = Math.round((w < 520 ? 9 : w < 900 ? 11 : w > 1700 ? 14 : 12.5) * dpr)
    this.px = px
    this.g.font = `400 ${px}px ${FONT}`
    this.cw = Math.max(1, Math.round(this.g.measureText('M').width))
    this.ch = Math.round(px * 1.32)
    this.cols = Math.max(20, Math.floor(w * dpr / this.cw))
    this.rows = Math.max(5, Math.floor(h * dpr / this.ch))
    this.canvas.width = this.cols * this.cw
    this.canvas.height = this.rows * this.ch
    this.canvas.style.width = this.canvas.width / dpr + 'px'
    this.canvas.style.height = this.canvas.height / dpr + 'px'
    this.bytes = new Uint8Array(this.cols * this.rows * 12)
    this.cells = new Uint32Array(this.bytes.buffer)
    this.prev = new Uint32Array(this.cells.length).fill(0xffffffff)
    this.el.querySelector('.size').textContent = `${this.cols}×${this.rows}`
    if (this.id >= 0) this.draw(0)
  }

  start() {
    this.id = idle.create(this.want, lang)
    this.level = this.want
    this.el.querySelector('.status').style.display = 'none'
    this.draw(0)
    if (this.paused) for (let i = 0; i < 60; i++) this.draw(0.2) // a full first picture
  }

  setLevel(n) {
    if (n === this.want && this.id >= 0 && this.level === n) return
    this.want = n
    if (this.id < 0) return
    idle.level(this.id, n)
    this.level = n
    this.draw(0)
    if (this.paused) for (let i = 0; i < 40; i++) this.draw(0.2)
  }

  key(code) { return this.id >= 0 && idle.key(this.id, code) }

  tick(now) {
    if (this.id < 0 || this.paused || !(this.visible || this.full)) { this.last = now; return }
    if (now - this.last < FRAME - 4) return
    this.draw((now - this.last) / 1000)
    this.last = now
  }

  draw(dt) {
    if (!this.cells) return
    this.level = idle.frame(this.id, this.cols, this.rows, dt, this.bytes)
    const { g, cells: c, prev: p, cols, cw, ch, px } = this
    g.textBaseline = 'alphabetic'
    const base = Math.round((ch + px * .72) / 2)
    let font = ''
    for (let i = 0, n = 0; i < c.length; i += 3, n++) {
      const r = c[i]
      if (c[i] === p[i] && c[i + 1] === p[i + 1] && c[i + 2] === p[i + 2]) continue
      if (r === 0) continue // right half, painted with its left half
      const x = (n % cols) * cw, y = Math.floor(n / cols) * ch
      const wide = (n + 1) % cols && c[i + 3] === 0
      const w = wide ? cw * 2 : cw
      const at = c[i + 1] >>> 25, f = c[i + 1] & 0x1ffffff
      g.fillStyle = c[i + 2] ? color(c[i + 2]) : BG
      g.fillRect(x, y, w, ch)
      if (r === 32) continue
      g.fillStyle = f ? color(f) : FG
      if (this.shape(r, x, y, w)) continue
      const want = `${at & 4 ? 'italic ' : ''}${at & 1 ? 700 : 400} ${px}px ${FONT}`
      if (want !== font) g.font = font = want
      // U+FE0E keeps symbols from turning into emoji
      g.fillText(String.fromCodePoint(r) + (r > 0x22ff && r < 0x2b00 ? '\ufe0e' : ''), x, y + base, w)
    }
    p.set(c)
  }

  // Glyphs that must fill or join cells are painted, not typeset.
  shape(r, x, y, w) {
    const { g, ch } = this
    if (r >= 0x2800 && r <= 0x28ff) {
      const b = r - 0x2800, s = Math.max(1, Math.round(w / 3.6))
      const bits = [[1, 8], [2, 16], [4, 32], [64, 128]]
      for (let j = 0; j < 4; j++) for (let k = 0; k < 2; k++) if (b & bits[j][k]) g.fillRect(Math.round(x + w * (k + .5) / 2 - s / 2), Math.round(y + ch * (j + .5) / 4 - s / 2), s, s)
      return true
    }
    const s = String.fromCharCode(r), box = BOX[s], t = Math.max(1, Math.round(w / 9))
    if (box) {
      const mx = x + (w - t >> 1), my = y + (ch - t >> 1)
      if (box.includes('u')) g.fillRect(mx, y, t, my - y + t)
      if (box.includes('d')) g.fillRect(mx, my, t, y + ch - my)
      if (box.includes('l')) g.fillRect(x, my, mx - x + t, t)
      if (box.includes('r')) g.fillRect(mx, my, x + w - mx, t)
      return true
    }
    const cx = x + w / 2, cy = y + ch / 2
    const h = Math.round(ch / 2), q = Math.round(w / 2)
    const rect = (a, b, c, d) => { g.fillRect(a, b, c, d); return true }
    switch (s) {
      case '█': return rect(x, y, w, ch)
      case '▀': return rect(x, y, w, h)
      case '▄': return rect(x, y + h, w, ch - h)
      case '▌': return rect(x, y, q, ch)
      case '▐': return rect(x + q, y, w - q, ch)
      case '▘': return rect(x, y, q, h)
      case '▝': return rect(x + q, y, w - q, h)
      case '▛': g.fillRect(x, y, w, h); return rect(x, y + h, q, ch - h)
      case '▜': g.fillRect(x, y, w, h); return rect(x + q, y + h, w - q, ch - h)
      case '┃': return rect(x + w / 2 - t, y, t * 2, ch)
      case '╹': return rect(x + w / 2 - t, y, t * 2, h)
      case '░': g.globalAlpha = .25; g.fillRect(x, y, w, ch); g.globalAlpha = 1; return true
      case '■': case '◼': case '▪': { const d = Math.round(w * (s === '▪' ? .5 : .8)); return rect(Math.round(cx - d / 2), Math.round(cy - d / 2), d, d) }
      case '●': case '⏺': case '•': g.beginPath(); g.arc(cx, cy, w * (s === '•' ? .2 : .36), 0, 7); g.fill(); return true
      case '⏵': case '▸': g.beginPath(); g.moveTo(cx - w * .3, cy - w * .4); g.lineTo(cx + w * .4, cy); g.lineTo(cx - w * .3, cy + w * .4); g.fill(); return true
    }
    return false
  }
}

const terms = $('.term').map((el) => new Term(el))
const byId = Object.fromEntries(terms.map((t) => [t.el.id, t]))
const { hero, stage } = byId

// ---- page color and level follow whichever terminal is being looked at

function paint() {
  const mid = innerHeight * (innerWidth <= 820 ? .78 : .5) // below the sticky terminal on phones
  const step = $('[data-step]').find((el) => { const r = el.getBoundingClientRect(); return r.top <= mid && r.bottom > mid })
  if (step && step.closest('.steps')) stage.setLevel(+step.dataset.step)
  body.dataset.level = step ? step.dataset.step : hero.level
  $('.dial button').forEach((b) => b.setAttribute('aria-pressed', +b.dataset.level === hero.level))
}
addEventListener('scroll', paint, { passive: true })
addEventListener('resize', paint)

$('.dial button').forEach((b) => b.addEventListener('click', () => { hero.setLevel(+b.dataset.level); paint() }))

const label = (t) => $('[data-pause]', t.el).forEach((b) => { b.textContent = t.paused ? b.dataset.paused : b.dataset.playing })
terms.forEach((t) => {
  label(t)
  $('[data-pause]', t.el).forEach((b) => b.addEventListener('click', () => { t.paused = !t.paused; label(t) }))
  t.screen.addEventListener('click', () => { if (t.full) t.key(110) }) // tap for the next scene
  t.el.addEventListener('keydown', (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return
    if (e.key === 'Escape' && t.full) return leave()
    // Outside fullscreen only the terminal itself takes keys, so page shortcuts keep working.
    if (e.target.closest('button') || e.key.length !== 1) return
    if (e.key === ' ') { e.preventDefault(); t.paused = !t.paused; label(t); return }
    if (t.key(e.key.charCodeAt(0)) && t.full) leave()
    t.draw(0)
    paint()
  })
})

// ---- resizing the hero

const grip = hero.el.querySelector('.grip')
function size(w, h) {
  const max = hero.el.parentElement.clientWidth - 2 * parseFloat(getComputedStyle(hero.el.parentElement).paddingLeft)
  hero.el.style.width = Math.min(max, Math.max(280, w)) + 'px'
  hero.el.style.height = Math.min(1400, Math.max(300, h)) + 'px'
}
grip.addEventListener('pointerdown', (e) => {
  e.preventDefault()
  grip.setPointerCapture(e.pointerId)
  const r = hero.el.getBoundingClientRect(), x = e.clientX, y = e.clientY
  // the window is centered, so it grows on both sides
  const move = (m) => size(r.width + (m.clientX - x) * 2, r.height + m.clientY - y)
  const up = () => { grip.removeEventListener('pointermove', move); grip.removeEventListener('pointerup', up); grip.removeEventListener('pointercancel', up) }
  grip.addEventListener('pointermove', move)
  grip.addEventListener('pointerup', up)
  grip.addEventListener('pointercancel', up)
})
grip.addEventListener('keydown', (e) => {
  const d = { ArrowLeft: [-40, 0], ArrowRight: [40, 0], ArrowUp: [0, -40], ArrowDown: [0, 40] }[e.key]
  if (!d) return
  e.preventDefault()
  const r = hero.el.getBoundingClientRect()
  size(r.width + d[0], r.height + d[1])
})

// ---- fullscreen: keeps the display awake and hides the pointer

let full = null, wake = null, quiet = 0
async function lock() {
  try { wake = await navigator.wakeLock?.request('screen') } catch { wake = null }
}
function stir() {
  if (!full) return
  full.el.classList.remove('quiet')
  clearTimeout(quiet)
  quiet = setTimeout(() => full?.el.classList.add('quiet'), 2500)
}
function enter(t) {
  if (full) return leave()
  full = t
  t.full = true
  t.paused = false
  label(t)
  t.el.classList.add('full')
  body.classList.add('locked')
  t.screen.focus({ preventScroll: true })
  t.el.requestFullscreen?.().catch(() => {})
  lock()
  stir()
}
function leave() {
  const t = full
  if (!t) return
  full = null
  t.full = false
  t.el.classList.remove('full', 'quiet')
  body.classList.remove('locked')
  if (document.fullscreenElement) document.exitFullscreen().catch(() => {})
  wake?.release().catch(() => {})
  wake = null
  paint()
}
$('[data-full]').forEach((b) => b.addEventListener('click', () => enter(byId[b.dataset.full])))
document.addEventListener('fullscreenchange', () => { if (!document.fullscreenElement) leave() })
document.addEventListener('visibilitychange', () => { if (full && !document.hidden) lock() })
addEventListener('pointermove', stir)

// ---- small things

$('[data-copy]').forEach((b) => {
  const text = b.textContent
  b.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText(b.dataset.copy) } catch { return }
    b.textContent = b.dataset.done
    setTimeout(() => { b.textContent = text }, 1800)
  })
})
document.addEventListener('click', (e) => { const d = $('.lang')[0]; if (!d.contains(e.target)) d.open = false })
document.addEventListener('keydown', (e) => { if (e.key === 'Escape') $('.lang')[0].open = false })

const here = document.documentElement.lang.split('-')[0]
for (const l of navigator.languages || []) {
  const code = l.toLowerCase().split('-')[0]
  if (code === here) break
  const a = $('.lang a').find((x) => x.lang.toLowerCase().split('-')[0] === code)
  if (a) {
    const s = $('.suggest')[0], link = s.querySelector('a')
    link.href = a.href
    link.lang = a.lang
    link.textContent = a.textContent
    s.hidden = false
    break
  }
}

// ---- boot

const q = new URLSearchParams(location.search).get('level')
if (/^[1-5]$/.test(q)) hero.want = hero.level = +q
else if (innerWidth < 700) hero.want = hero.level = 1
paint()

async function boot() {
  const go = new Go()
  const res = await fetch(new URL(`idle.wasm.gz?v=${body.dataset.v}`, root))
  if (!res.ok) throw new Error(`wasm: ${res.status}`)
  // Decompress here: not every static host compresses .wasm. Some servers already unpack .gz, so sniff.
  const raw = new Uint8Array(await res.arrayBuffer())
  const bytes = raw[0] === 0x1f && raw[1] === 0x8b
    ? await new Response(new Blob([raw]).stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer()
    : raw
  const ready = new Promise((ok) => { globalThis.idleReady = ok })
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject)
  go.run(instance)
  await ready
  await document.fonts.load('400 14px "JetBrains Mono"').catch(() => {})
  await document.fonts.load('700 14px "JetBrains Mono"').catch(() => {})
  for (const t of terms) { t.fit(); t.start() }
  let level = 0
  const loop = (now) => {
    for (const t of terms) t.tick(now)
    if (hero.level !== level) { level = hero.level; paint() }
    requestAnimationFrame(loop)
  }
  requestAnimationFrame(loop)
}

const s = document.createElement('script')
s.src = new URL(`wasm_exec.js?v=${body.dataset.v}`, root)
const fail = (e) => {
  console.error(e)
  $('.status').forEach((p) => { p.textContent = document.getElementById('failed').innerHTML })
}
s.onload = () => boot().catch(fail)
s.onerror = fail
document.head.append(s)
