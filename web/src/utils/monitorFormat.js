export const BYTES_PER_KB = 1024
export const SECONDS_PER_MINUTE = 60
export const SECONDS_PER_HOUR = 3600
export const SECONDS_PER_DAY = 86400
export const THERMAL_WARN_CELSIUS = 75

const BYTE_UNITS = ['B', 'KB', 'MB', 'GB', 'TB']

export const formatPct = (val) => {
  const n = Number(val)
  if (!Number.isFinite(n)) return '0.0%'
  return `${n.toFixed(1)}%`
}

export const formatBytes = (bytes) => {
  const b = Number(bytes)
  if (!Number.isFinite(b) || b <= 0) return '0 B'
  const i = Math.min(Math.floor(Math.log(b) / Math.log(BYTES_PER_KB)), BYTE_UNITS.length - 1)
  return `${(b / Math.pow(BYTES_PER_KB, i)).toFixed(1)} ${BYTE_UNITS[i]}`
}

export const formatUptime = (sec) => {
  const raw = Number(sec)
  const s = Number.isFinite(raw) && raw > 0 ? Math.floor(raw) : 0
  const d = Math.floor(s / SECONDS_PER_DAY)
  const h = Math.floor((s % SECONDS_PER_DAY) / SECONDS_PER_HOUR)
  const m = Math.floor((s % SECONDS_PER_HOUR) / SECONDS_PER_MINUTE)
  if (d > 0) return `${d}d ${h}h ${m}m`
  if (h > 0) return `${h}h ${m}m`
  return `${m}m`
}

export const formatClockTime = (ms) => {
  const n = Number(ms)
  if (!Number.isFinite(n) || n <= 0) return '--:--:--'
  return new Date(n).toTimeString().slice(0, 8)
}

export const plcTagType = (state) => {
  if (state === 'RUNNING') return 'success'
  if (state === 'FAULTED' || state === 'RETAIN_MISMATCH') return 'danger'
  if (state === 'STOPPED') return 'warning'
  return 'info'
}
