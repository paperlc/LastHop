// Runs in the Clash Verge script engine, after the user's original main().
const chainOriginalMain = main;
main = function (input, ...args) {
  const c = chainOriginalMain(input, ...args) || input;
  const s = chainSettings;
  if (!s.on) return c;

  const nodes = c.proxies || [];
  const groups = c['proxy-groups'] || [];
  const prefix = '⟦前置⟧ ';
  const exitPrefix = '⟦出口⟧ ';
  const scoped = s.scope === 'groups';
  if (s.scope && s.scope !== 'all' && !scoped) throw new Error('出口作用范围无效');
  const reserved = new Set(['direct', 'reject', 'reject-drop', 'pass', 'compatible', 'dns']);
  if (Object.keys(c['proxy-providers'] || {}).length ||
      groups.some(g => g['include-all'] || g['include-all-proxies'] || g['include-all-providers'])) {
    throw new Error('出口仅支持显式节点列表，请先展开动态代理提供者');
  }
  if (nodes.concat(groups).some(p => p.name &&
      (p.name.startsWith(prefix) || (scoped && p.name.startsWith(exitPrefix))))) {
    throw new Error('前置节点或策略组名称冲突');
  }

  const makeExit = (name, upstream) => {
    const proxy = {
      name,
      type: s.protocol === 'https' ? 'http' : s.protocol,
      server: s.host,
      port: s.port,
      udp: false,
      'dialer-proxy': upstream,
    };
    if (s.username) {
      proxy.username = s.username;
      proxy.password = s.password;
    }
    if (s.protocol === 'https') proxy.tls = true;
    return proxy;
  };

  if (!scoped) {
    // Keep the public name of every leaf. Rules, nested groups, DIRECT and REJECT
    // continue to resolve exactly as in the original subscription.
    const upstreams = [];
    const exits = nodes.map(node => {
      if (reserved.has(String(node.type).toLowerCase())) return node;
      const upstream = prefix + node.name;
      upstreams.push({ ...node, name: upstream });
      return makeExit(node.name, upstream);
    });
    c.proxies = exits.concat(upstreams);
    return c;
  }

  const selected = new Set((s.groups || []).map(name => name.trim()).filter(Boolean));
  if (!selected.size) throw new Error('请至少填写一个策略组名称');
  const byName = new Map(groups.map(group => [group.name, group]));
  const missing = [...selected].filter(name => !byName.has(name));
  if (missing.length) throw new Error('找不到策略组：' + missing.join('、'));

  const reachesSelected = (name, seen = new Set()) => {
    if (seen.has(name)) return false;
    seen.add(name);
    const group = byName.get(name);
    for (const next of group.proxies || []) {
      if (selected.has(next)) return true;
      if (byName.has(next) && reachesSelected(next, seen)) return true;
    }
    return false;
  };
  for (const name of selected) {
    if (reachesSelected(name)) throw new Error('不能同时选择相互嵌套的策略组');
  }

  const exits = [];
  const wrapped = [];
  for (const group of groups) {
    if (!selected.has(group.name)) {
      wrapped.push(group);
      continue;
    }
    const upstream = prefix + group.name;
    const exitName = exitPrefix + group.name;
    wrapped.push(
      { name: group.name, type: 'select', proxies: [exitName] },
      { ...group, name: upstream },
    );
    exits.push(makeExit(exitName, upstream));
  }
  c.proxies = nodes.concat(exits);
  c['proxy-groups'] = wrapped;
  return c;
};
