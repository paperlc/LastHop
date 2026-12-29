import type { ProxyViewV1_Serialize } from './bindings'

/** Preserve the public leaf's delay, health and record ID. The transport
 * shown to the user is the actual subscription hop. */
export function exitView(view: ProxyViewV1_Serialize) {
  const prefix = '⟦前置⟧ '
  const nodes = Object.values(view.records).filter(p => p.source.kind === 'core')
  const byName = new Map(nodes.map(p => [p.name, p]))
  const hidden = new Set<string>()
  for (const upstream of nodes) {
    if (!upstream.name.startsWith(prefix)) continue
    const node = byName.get(upstream.name.slice(prefix.length))
    if (!node || !/^(socks5|http)$/i.test(node.type)) continue
    node.type = upstream.type
    hidden.add(upstream.recordId)
  }
  if (!hidden.size) return view
  for (const id of hidden) delete view.records[id]
  view.standalone = view.standalone.filter(id => !hidden.has(id))
  for (const group of [...view.groups, view.global]) {
    if (group) group.members = group.members.filter(m => m.kind !== 'node' || !hidden.has(m.recordId))
  }
  return view
}
