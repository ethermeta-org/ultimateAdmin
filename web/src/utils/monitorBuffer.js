import { BYTES_PER_KB, formatClockTime } from './monitorFormat.js'

export const WINDOW_DURATION_MS = Object.freeze({
  '5m': 5 * 60 * 1000,
  '15m': 15 * 60 * 1000,
  '1h': 60 * 60 * 1000
})
export const DEFAULT_WINDOW = '15m'
export const MAX_BUFFER_POINTS = 3600
export const RECONNECT_BASE_MS = 1000
export const RECONNECT_MAX_MS = 10000

const SERIES_KEYS = ['timestamps', 'labels', 'cpu', 'mem', 'swap', 'rxKB', 'txKB', 'pllErr', 'pllMax']

export function createMonitorBuffer() {
  return {
    timestamps: [],
    labels: [],
    cpu: [],
    mem: [],
    swap: [],
    rxKB: [],
    txKB: [],
    pllErr: [],
    pllMax: []
  }
}

export function windowDurationFor(windowParam) {
  return WINDOW_DURATION_MS[windowParam] || WINDOW_DURATION_MS[DEFAULT_WINDOW]
}

function appendSampleArrays(buf, sample) {
  if (!sample || typeof sample !== 'object') return false
  const ts = Number(sample.timestampMs)
  if (!Number.isFinite(ts) || ts <= 0) return false

  const os = sample.os || {}
  const ecat = sample.runtime?.ecat
  const netList = Array.isArray(os.net) ? os.net : []
  let rxBytes = 0
  let txBytes = 0
  for (let i = 0; i < netList.length; i++) {
    rxBytes += Number(netList[i]?.rxBytesPerSec || 0)
    txBytes += Number(netList[i]?.txBytesPerSec || 0)
  }

  buf.timestamps.push(ts)
  buf.labels.push(formatClockTime(ts))
  buf.cpu.push(Number((Number(os.cpuTotalPct) || 0).toFixed(1)))
  buf.mem.push(Number((Number(os.memUsedPct) || 0).toFixed(1)))
  buf.swap.push(Number((Number(os.swapUsedPct) || 0).toFixed(1)))
  buf.rxKB.push(Number((rxBytes / BYTES_PER_KB).toFixed(1)))
  buf.txKB.push(Number((txBytes / BYTES_PER_KB).toFixed(1)))
  buf.pllErr.push(ecat?.available ? ecat.pllErrNs : null)
  buf.pllMax.push(ecat?.available ? ecat.pllErrMaxNs : null)
  return true
}

export function trimMonitorBuffer(buf, windowParam = DEFAULT_WINDOW, maxPoints = MAX_BUFFER_POINTS) {
  const n = buf.timestamps.length
  if (n === 0) return buf

  const newest = buf.timestamps[n - 1]
  const cutoff = newest - windowDurationFor(windowParam)
  let drop = 0
  while (drop < n && buf.timestamps[drop] < cutoff) {
    drop++
  }
  const excess = n - drop - maxPoints
  if (excess > 0) {
    drop += excess
  }
  if (drop > 0) {
    for (const key of SERIES_KEYS) {
      buf[key] = buf[key].slice(drop)
    }
  }
  return buf
}

export function pushMonitorSample(buf, sample, windowParam = DEFAULT_WINDOW, maxPoints = MAX_BUFFER_POINTS) {
  if (!appendSampleArrays(buf, sample)) return false
  trimMonitorBuffer(buf, windowParam, maxPoints)
  return true
}

export function replaceMonitorHistory(samples, windowParam = DEFAULT_WINDOW, maxPoints = MAX_BUFFER_POINTS) {
  const buf = createMonitorBuffer()
  if (Array.isArray(samples)) {
    for (let i = 0; i < samples.length; i++) {
      appendSampleArrays(buf, samples[i])
    }
    trimMonitorBuffer(buf, windowParam, maxPoints)
  }
  return buf
}
