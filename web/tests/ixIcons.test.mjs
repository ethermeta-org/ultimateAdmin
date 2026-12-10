import test from 'node:test'
import assert from 'node:assert/strict'
import {
  IX_ICON_CATALOG,
  IX_ICON_NAMES,
  resolveIxIcon
} from '../src/utils/ixIcons.js'

test('resolveIxIcon resolves all seeded backend SQLite menu icons cleanly', () => {
  const seededBackendIcons = [
    'odometer',
    'monitor',
    'setting',
    'user',
    'avatar',
    'tickets',
    'list',
    'document'
  ]

  for (const icon of seededBackendIcons) {
    const resolved = resolveIxIcon(icon)
    assert.ok(
      IX_ICON_NAMES.has(resolved),
      `Seeded icon "${icon}" resolved to unregistered icon "${resolved}"`
    )
    assert.notEqual(
      resolved,
      'app-menu',
      `Seeded icon "${icon}" should map to a dedicated Siemens iX icon instead of generic fallback`
    )
  }
})

test('resolveIxIcon passes through valid Siemens iX icons and normalizes casing', () => {
  assert.equal(resolveIxIcon('cogwheel'), 'cogwheel')
  assert.equal(resolveIxIcon('monitor-trend'), 'monitor-trend')
  assert.equal(resolveIxIcon('  USER_Management '), 'user-management')
  assert.equal(resolveIxIcon('Warning'), 'warning')
})

test('resolveIxIcon falls back cleanly for unknown or empty icon names', () => {
  assert.equal(resolveIxIcon(''), 'app-menu')
  assert.equal(resolveIxIcon(null), 'app-menu')
  assert.equal(resolveIxIcon('non-existent-icon-xyz'), 'app-menu')
  assert.equal(resolveIxIcon('unknown', 'dashboard'), 'dashboard')
})

test('IX_ICON_CATALOG only contains registered unique icon names', () => {
  assert.ok(IX_ICON_CATALOG.length >= 20)
  const seen = new Set()
  for (const entry of IX_ICON_CATALOG) {
    assert.ok(entry.name && entry.label)
    assert.ok(
      IX_ICON_NAMES.has(entry.name),
      `Catalog icon "${entry.name}" is missing from RAW_ICONS`
    )
    assert.ok(!seen.has(entry.name), `Duplicate catalog entry "${entry.name}"`)
    seen.add(entry.name)
  }
})

