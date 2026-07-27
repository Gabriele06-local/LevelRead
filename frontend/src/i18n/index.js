import en from './en.js'
import it from './it.js'
import es from './es.js'
import fr from './fr.js'

const locales = { en, it, es, fr }
const FALLBACK = 'en'

let current = FALLBACK
let t = locales[current]
let listeners = []

function flatten(obj, prefix = '') {
  let result = {}
  for (const [key, val] of Object.entries(obj)) {
    const path = prefix ? prefix + '.' + key : key
    if (val && typeof val === 'object' && !Array.isArray(val)) {
      Object.assign(result, flatten(val, path))
    } else {
      result[path] = val
    }
  }
  return result
}

const flat = {}
for (const [lang, dict] of Object.entries(locales)) {
  flat[lang] = flatten(dict)
}

export function setLocale(lang) {
  if (!locales[lang]) return
  current = lang
  t = locales[lang]
  listeners.forEach(fn => fn(lang))
  document.documentElement.lang = lang
}

export function getLocale() { return current }

export function getAvailable() { return Object.keys(locales) }

export function __(key, ...args) {
  const val = flat[current]?.[key] ?? flat[FALLBACK]?.[key] ?? key
  if (typeof val === 'function') return val(...args)
  if (args.length) return val.replace(/{(\d+)}/g, (_, i) => args[i])
  return val
}

export function onChange(fn) {
  listeners.push(fn)
  return () => { listeners = listeners.filter(f => f !== fn) }
}

const saved = typeof localStorage !== 'undefined' ? localStorage.getItem('locale') : null
if (saved && locales[saved]) setLocale(saved)
