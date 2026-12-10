import test from 'node:test'
import assert from 'node:assert/strict'

import {
  formatPct,
  formatBytes,
  formatUptime,
  formatClockTime,
  plcTagType
} from '../src/utils/monitorFormat.js'
import {
  createMonitorBuffer,
  pushMonitorSample,
  replaceMonitorHistory,
  WINDOW_DURATION_MS
} from '../src/utils/monitorBuffer.js'

test('monitorFormat handles numbers, nulls, NaN, and units', () => {
  assert.equal(formatPct(undefined), '0.0%')
  assert.equal(formatPct(Number.NaN), '0.0%')
  assert.equal(formatPct(42.349), '42.3%')

  assert.equal(formatBytes(0), '0 B')
  assert.equal(formatBytes(-5), '0 B')
  assert.equal(formatBytes(null), '0 B')
  assert.equal(formatBytes(1536), '1.5 KB')
  assert.equal(formatBytes(2 * 1024 * 1024 * 1024), '2.0 GB')

  assert.equal(formatUptime(null), '0m')
  assert.equal(formatUptime(3660), '1h 1m')
  assert.equal(formatUptime(90060), '1d 1h 1m')

  assert.equal(formatClockTime(0), '--:--:--')
  assert.equal(formatClockTime(NaN), '--:--:--')
  assert.match(formatClockTime(1700000000000), /^\d{2}:\d{2}:\d{2}$/)

  assert.equal(plcTagType('RUNNING'), 'success')
  assert.equal(plcTagType('FAULTED'), 'danger')
  assert.equal(plcTagType('RETAIN_MISMATCH'), 'danger')
  assert.equal(plcTagType('STOPPED'), 'warning')
  assert.equal(plcTagType('UNKNOWN'), 'info')
})

test('monitorBuffer slides time window and caps max points', () => {
  const buf = createMonitorBuffer()
  const t0 = 1_700_000_000_000

  assert.equal(pushMonitorSample(buf, null, '5m'), false)
  assert.equal(pushMonitorSample(buf, { timestampMs: 0 }, '5m'), false)

  assert.equal(
    pushMonitorSample(
      buf,
      {
        timestampMs: t0,
        os: {
          cpuTotalPct: 25.55,
          memUsedPct: 60.12,
          swapUsedPct: 0,
          net: [
            { rxBytesPerSec: 1024, txBytesPerSec: 2048 },
            { rxBytesPerSec: 512, txBytesPerSec: 1024 }
          ]
        },
        runtime: { ecat: { available: false, pllErrNs: 99, pllErrMaxNs: 199 } }
      },
      '5m'
    ),
    true
  )
  assert.deepEqual(buf.cpu, [25.6])
  assert.deepEqual(buf.rxKB, [1.5])
  assert.deepEqual(buf.txKB, [3])
  assert.deepEqual(buf.pllErr, [null])

  // Advancing beyond 5m window evicts older point.
  const tLate = t0 + WINDOW_DURATION_MS['5m'] + 1000
  pushMonitorSample(
    buf,
    {
      timestampMs: tLate,
      os: { cpuTotalPct: 50, memUsedPct: 70 },
      runtime: { ecat: { available: true, pllErrNs: -12, pllErrMaxNs: 34 } }
    },
    '5m'
  )
  assert.equal(buf.timestamps.length, 1)
  assert.equal(buf.timestamps[0], tLate)
  assert.deepEqual(buf.pllErr, [-12])
  assert.deepEqual(buf.pllMax, [34])
})

test('replaceMonitorHistory enforces maxPoints and ignores invalid items', () => {
  const base = 1_700_000_000_000
  const raw = [{ invalid: true }]
  for (let i = 0; i < 10; i++) {
    raw.push({ timestampMs: base + i * 1000, os: { cpuTotalPct: i } })
  }
  const buf = replaceMonitorHistory(raw, '15m', 4)
  assert.deepEqual(buf.timestamps, [base + 6000, base + 7000, base + 8000, base + 9000])
  assert.deepEqual(buf.cpu, [6, 7, 8, 9])
})
