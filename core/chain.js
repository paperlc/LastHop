// Runs in the Clash Verge script engine, after the user's original main().
const chainOriginalMain = main;
main = function (input, ...args) {
  const c = chainOriginalMain(input, ...args) || input;
  const s = chainSettings;
  if (!s.on) return c;

  const nodes = c.proxies || [];
  const groups = c['proxy-groups'] || [];
  const prefix = '⟦前置⟧ ';
  const reserved = new Set(['direct', 'reject', 'reject-drop', 'pass', 'compatible', 'dns']);
  if (Object.keys(c['proxy-providers'] || {}).length ||
      groups.some(g => g['include-all'] || g['include-all-proxies'] || g['include-all-providers'])) {
    throw new Error('出口仅支持显式节点列表，请先展开动态代理提供者');
  }
  if (nodes.concat(groups).some(p => p.name && p.name.startsWith(prefix))) {
    throw new Error('前置节点名称冲突');
  }

  // Keep the public name of every leaf. Rules, nested groups, DIRECT and REJECT
  // continue to resolve exactly as in the original subscription.
  const upstreams = [];
  const exits = nodes.map(node => {
    if (reserved.has(String(node.type).toLowerCase())) return node;
    const upstream = prefix + node.name;
    upstreams.push({ ...node, name: upstream });
    const proxy = {
      name: node.name,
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
  });
  c.proxies = exits.concat(upstreams);
  return c;
};
