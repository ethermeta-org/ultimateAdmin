export function resolveNodeKey(node, idKey = 'id', fallbackIndex) {
  const key =
    typeof idKey === 'function' ? idKey(node, fallbackIndex) : node?.[idKey]
  return key ?? fallbackIndex
}

export function collectDescendantIds(node, idKey = 'id', childrenKey = 'children') {
  if (!node) return []
  const ids = [node[idKey]]
  const children = node[childrenKey]
  if (Array.isArray(children)) {
    for (const child of children) {
      ids.push(...collectDescendantIds(child, idKey, childrenKey))
    }
  }
  return ids
}

export function collectAllIds(nodes, idKey = 'id', childrenKey = 'children') {
  const ids = []
  if (!Array.isArray(nodes)) return ids
  for (const node of nodes) {
    ids.push(...collectDescendantIds(node, idKey, childrenKey))
  }
  return ids
}

export function collectParentIds(nodes, idKey = 'id', childrenKey = 'children') {
  const ids = []
  if (!Array.isArray(nodes)) return ids
  for (let i = 0; i < nodes.length; i++) {
    const node = nodes[i]
    const children = node?.[childrenKey]
    if (Array.isArray(children) && children.length > 0) {
      ids.push(resolveNodeKey(node, idKey, i))
      ids.push(...collectParentIds(children, idKey, childrenKey))
    }
  }
  return ids
}

export function buildParentMap(nodes, idKey = 'id', childrenKey = 'children', parent = null, map = new Map()) {
  if (!Array.isArray(nodes)) return map
  for (const node of nodes) {
    const key = node[idKey]
    map.set(key, { node, parent })
    const children = node[childrenKey]
    if (Array.isArray(children) && children.length > 0) {
      buildParentMap(children, idKey, childrenKey, node, map)
    }
  }
  return map
}

export function filterTree(nodes, predicate, childrenKey = 'children') {
  if (!Array.isArray(nodes)) return []
  const result = []
  for (const node of nodes) {
    const filteredChildren = Array.isArray(node[childrenKey])
      ? filterTree(node[childrenKey], predicate, childrenKey)
      : []
    if (predicate(node) || filteredChildren.length > 0) {
      result.push({
        ...node,
        [childrenKey]: filteredChildren
      })
    }
  }
  return result
}

export function getNodeCheckState(
  node,
  checkedSet,
  { idKey = 'id', childrenKey = 'children', checkStrictly = false } = {}
) {
  const children = node?.[childrenKey]
  if (checkStrictly || !Array.isArray(children) || children.length === 0) {
    return checkedSet.has(node[idKey]) ? 'checked' : 'unchecked'
  }
  let hasChecked = false
  let hasUnchecked = false
  for (const child of children) {
    const childState = getNodeCheckState(child, checkedSet, {
      idKey,
      childrenKey,
      checkStrictly
    })
    if (childState === 'indeterminate') return 'indeterminate'
    if (childState === 'checked') hasChecked = true
    else hasUnchecked = true
    if (hasChecked && hasUnchecked) return 'indeterminate'
  }
  return hasChecked ? 'checked' : 'unchecked'
}

export function toggleTreeNode(
  checkedIds,
  node,
  checked,
  {
    idKey = 'id',
    childrenKey = 'children',
    checkStrictly = false,
    parentMap = null
  } = {}
) {
  const next = new Set(checkedIds)
  if (checkStrictly) {
    if (checked) next.add(node[idKey])
    else next.delete(node[idKey])
    return Array.from(next)
  }

  const descendants = collectDescendantIds(node, idKey, childrenKey)
  for (const id of descendants) {
    if (checked) next.add(id)
    else next.delete(id)
  }

  if (parentMap) {
    let cursor = parentMap.get(node[idKey])?.parent || null
    while (cursor) {
      const children = cursor[childrenKey] || []
      const allChildrenChecked =
        children.length > 0 &&
        children.every(
          (child) =>
            getNodeCheckState(child, next, {
              idKey,
              childrenKey,
              checkStrictly: false
            }) === 'checked'
        )
      if (allChildrenChecked) next.add(cursor[idKey])
      else next.delete(cursor[idKey])
      cursor = parentMap.get(cursor[idKey])?.parent || null
    }
  }

  return Array.from(next)
}

export function collectCheckedAndIndeterminateNodes(
  nodes,
  checkedSet,
  { idKey = 'id', childrenKey = 'children', checkStrictly = false } = {}
) {
  const result = []
  if (!Array.isArray(nodes)) return result
  for (const node of nodes) {
    const state = getNodeCheckState(node, checkedSet, {
      idKey,
      childrenKey,
      checkStrictly
    })
    if (state !== 'unchecked') {
      result.push(node)
    }
    const children = node?.[childrenKey]
    if (Array.isArray(children) && children.length > 0) {
      result.push(
        ...collectCheckedAndIndeterminateNodes(children, checkedSet, {
          idKey,
          childrenKey,
          checkStrictly
        })
      )
    }
  }
  return result
}

export function collectCheckedLeafNodes(
  nodes,
  checkedSet,
  { idKey = 'id', childrenKey = 'children' } = {}
) {
  const result = []
  if (!Array.isArray(nodes)) return result
  for (const node of nodes) {
    const children = node?.[childrenKey]
    if (!Array.isArray(children) || children.length === 0) {
      if (checkedSet.has(node[idKey])) {
        result.push(node)
      }
    } else {
      result.push(
        ...collectCheckedLeafNodes(children, checkedSet, {
          idKey,
          childrenKey
        })
      )
    }
  }
  return result
}

export function flattenExpandableRows(
  nodes,
  expandedSet,
  { idKey = 'id', childrenKey = 'children', depth = 0 } = {}
) {
  if (!Array.isArray(nodes)) return []
  const rows = []
  for (let i = 0; i < nodes.length; i++) {
    const node = nodes[i]
    const key = resolveNodeKey(node, idKey, i)
    const children = node[childrenKey]
    const hasChildren = Array.isArray(children) && children.length > 0
    const expanded = hasChildren && expandedSet.has(key)
    rows.push({
      row: node,
      key,
      depth,
      hasChildren,
      expanded
    })
    if (expanded) {
      rows.push(
        ...flattenExpandableRows(children, expandedSet, {
          idKey,
          childrenKey,
          depth: depth + 1
        })
      )
    }
  }
  return rows
}
