import en from './en.js'
import it from './it.js'
import es from './es.js'
import fr from './fr.js'

const locales = { en, it, es, fr }
const FALLBACK = 'en'

let current = FALLBACK
let listeners = []

function resolve(obj, key) {
  const parts = key.split('.')
  let val = obj
  for (const p of parts) {
    if (val == null || typeof val !== 'object') return undefined
    if (Array.isArray(val)) {
      const idx = parseInt(p, 10)
      if (isNaN(idx) || idx < 0 || idx >= val.length) return undefined
      val = val[idx]
    } else {
      val = val[p]
    }
  }
  return val
}

export function setLocale(lang) {
  if (!locales[lang]) return
  current = lang
  listeners.forEach(fn => fn(lang))
  document.documentElement.lang = lang
}

export function getLocale() { return current }

export function getAvailable() { return Object.keys(locales) }

export function __(key, ...args) {
  const src = locales[current] || locales[FALLBACK]
  const fallback = locales[FALLBACK]
  let val = resolve(src, key)
  if (val === undefined) val = resolve(fallback, key)
  if (val === undefined) return key
  if (typeof val === 'function') return val(...args)
  if (args.length) return String(val).replace(/{(\d+)}/g, (_, i) => args[i])
  return val
}

export function onChange(fn) {
  listeners.push(fn)
  return () => { listeners = listeners.filter(f => f !== fn) }
}

const saved = typeof localStorage !== 'undefined' ? localStorage.getItem('locale') : null
if (saved && locales[saved]) setLocale(saved)
