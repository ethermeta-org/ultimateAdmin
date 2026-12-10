import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildParentMap,
  collectCheckedAndIndeterminateNodes,
  collectCheckedLeafNodes,
  filterTree,
  flattenExpandableRows,
  getNodeCheckState,
  toggleTreeNode
} from '../src/utils/treeSelection.js'

const sampleTree = [
  {
    id: 'group-a',
    label: '系统用户',
    children: [
      { id: '1', label: '创建用户' },
      { id: '2', label: '删除用户' }
    ]
  },
  {
    id: 'group-b',
    label: '系统监控',
    children: [
      {
        id: '3',
        label: '读取监控',
        children: [{ id: '4', label: '读取温度' }]
      }
    ]
  }
]

test('toggleTreeNode supports checkStrictly mode independently', () => {
  const next = toggleTreeNode([], sampleTree[0], true, { checkStrictly: true })
  assert.deepEqual(next, ['group-a'])

  const removed = toggleTreeNode(['group-a', '1'], sampleTree[0], false, {
    checkStrictly: true
  })
  assert.deepEqual(removed, ['1'])
})

test('toggleTreeNode cascades children and syncs parent state when not strict', () => {
  const parentMap = buildParentMap(sampleTree)
  let checked = toggleTreeNode([], sampleTree[0], true, {
    checkStrictly: false,
    parentMap
  })
  assert.deepEqual(new Set(checked), new Set(['group-a', '1', '2']))

  checked = toggleTreeNode(checked, sampleTree[0].children[0], false, {
    checkStrictly: false,
    parentMap
  })
  assert.deepEqual(new Set(checked), new Set(['2']))
  assert.equal(
    getNodeCheckState(sampleTree[0], new Set(checked), { checkStrictly: false }),
    'indeterminate'
  )

  checked = toggleTreeNode(checked, sampleTree[0].children[0], true, {
    checkStrictly: false,
    parentMap
  })
  assert.equal(
    getNodeCheckState(sampleTree[0], new Set(checked), { checkStrictly: false }),
    'checked'
  )
})

test('filterTree preserves ancestor chain for nested matches', () => {
  const filtered = filterTree(sampleTree, (n) => n.label.includes('温度'))
  assert.equal(filtered.length, 1)
  assert.equal(filtered[0].id, 'group-b')
  assert.equal(filtered[0].children[0].id, '3')
  assert.equal(filtered[0].children[0].children[0].id, '4')
})

test('collectCheckedAndIndeterminateNodes and collectCheckedLeafNodes match tree state', () => {
  const checked = new Set(['1'])
  const allIncluded = collectCheckedAndIndeterminateNodes(sampleTree, checked)
  assert.deepEqual(
    allIncluded.map((n) => n.id),
    ['group-a', '1']
  )
  const leaves = collectCheckedLeafNodes(sampleTree, checked)
  assert.deepEqual(
    leaves.map((n) => n.id),
    ['1']
  )
})

test('flattenExpandableRows expands only unlocked parent keys', () => {
  const collapsed = flattenExpandableRows(sampleTree, new Set())
  assert.deepEqual(
    collapsed.map((item) => [item.key, item.depth]),
    [
      ['group-a', 0],
      ['group-b', 0]
    ]
  )

  const expanded = flattenExpandableRows(sampleTree, new Set(['group-b', '3']))
  assert.deepEqual(
    expanded.map((item) => [item.key, item.depth]),
    [
      ['group-a', 0],
      ['group-b', 0],
      ['3', 1],
      ['4', 2]
    ]
  )
})

test('flattenExpandableRows supports function idKey and getNodeCheckState evaluates full tree', () => {
  const flat = flattenExpandableRows(sampleTree, new Set(), {
    idKey: (node) => `custom:${node.id}`
  })
  assert.deepEqual(
    flat.map((item) => item.key),
    ['custom:group-a', 'custom:group-b']
  )
  // Partially checked group-a (only child '1' checked) stays indeterminate against full sampleTree
  assert.equal(
    getNodeCheckState(sampleTree[0], new Set(['1']), { checkStrictly: false }),
    'indeterminate'
  )
})
