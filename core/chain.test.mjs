import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'

const transform = new Function('chainSettings','main', readFileSync(new URL('./chain.js',import.meta.url),'utf8')+';return main')
const runWith = (input,settings) => transform({
  host:'192.0.2.1', port:1080, protocol:'socks5', ...settings
}, c=>c)(structuredClone(input))
const run = (input,on=true,protocol='socks5') => runWith(input,{on,protocol})
const sample = {
  proxies: [{name:'A',type:'ss'}, {name:'B',type:'trojan'},{name:'local',type:'direct'}],
  'proxy-groups': [
    {name:'Auto',type:'url-test',proxies:['A','B']},
    {name:'Video',type:'select',proxies:['B','DIRECT']},
    {name:'Main',type:'select',proxies:['Auto','Video','local']}
  ],
  rules:['GEOSITE,cn,DIRECT','DOMAIN,ads.test,REJECT','DOMAIN,m.test,Video','IP-CIDR,192.0.2.0/24,A,no-resolve','MATCH,Main']
}
test('rule targets and all policy groups remain intact',()=>{
  const result=run(sample)
  assert.deepEqual(runWith(sample,{on:true,scope:'all'}),result)
  assert.deepEqual(result.rules,sample.rules)
  assert.deepEqual(result['proxy-groups'],sample['proxy-groups'])
  assert.deepEqual(result.proxies[2],sample.proxies[2])
  for(const name of ['A','B']){
    const node=result.proxies.find(p=>p.name===name)
    assert.equal(node.server,'192.0.2.1')
    assert.equal(node.type,'socks5')
    const upstream=result.proxies.find(p=>p.name===node['dialer-proxy'])
    assert.deepEqual({...upstream,name},sample.proxies.find(p=>p.name===name))
  }
})
test('disabled mode and TLS',()=>{
  assert.deepEqual(run(sample,false),sample)
  const tls=run(sample,true,'https').proxies[0]
  assert.equal(tls.type,'http')
  assert.equal(tls.tls,true)
})
test('unsupported sources and reserved names are not silently mixed',()=>{
  assert.throws(()=>run({...sample,'proxy-providers':{provider:{}}}))
  assert.throws(()=>run(run(sample)))
})
test('scoped mode wraps only the selected group and leaves leaf names alone',()=>{
  const result=runWith(sample,{on:true,scope:'groups',groups:['Video']})
  assert.deepEqual(result.rules,sample.rules)
  assert.deepEqual(result.proxies.slice(0,sample.proxies.length),sample.proxies)
  assert.equal(result.proxies.length,sample.proxies.length+1)
  const exit=result.proxies.find(p=>p.name==='⟦出口⟧ Video')
  assert.equal(exit.server,'192.0.2.1')
  assert.equal(exit['dialer-proxy'],'⟦前置⟧ Video')
  assert.deepEqual(result['proxy-groups'].find(g=>g.name==='Video'),{
    name:'Video',type:'select',proxies:['⟦出口⟧ Video']
  })
  const upstream=result['proxy-groups'].find(g=>g.name==='⟦前置⟧ Video')
  assert.deepEqual({...upstream,name:'Video'},sample['proxy-groups'].find(g=>g.name==='Video'))
  for(const name of ['Auto','Main']){
    assert.deepEqual(result['proxy-groups'].find(g=>g.name===name),sample['proxy-groups'].find(g=>g.name===name))
  }
})
test('scoped mode supports multiple independent groups',()=>{
  const result=runWith(sample,{on:true,scope:'groups',groups:['Auto','Video']})
  assert.equal(result.proxies.filter(p=>p.name.startsWith('⟦出口⟧ ')).length,2)
  assert.deepEqual(result['proxy-groups'].find(g=>g.name==='Main'),sample['proxy-groups'].find(g=>g.name==='Main'))
  for(const name of ['Auto','Video']){
    assert.equal(result.proxies.find(p=>p.name==='⟦出口⟧ '+name)['dialer-proxy'],'⟦前置⟧ '+name)
  }
})
test('scoped mode rejects missing, empty and nested selections',()=>{
  for(const groups of [[],['Missing'],['Main','Video'],['Main','Auto']]){
    assert.throws(()=>runWith(sample,{on:true,scope:'groups',groups}))
  }
  assert.throws(()=>runWith(sample,{on:true,scope:'unknown'}))
  assert.deepEqual(runWith(sample,{on:false,scope:'groups',groups:['Missing']}),sample)
})
test('scoped mode rejects generated name collisions',()=>{
  const scoped=input=>runWith(input,{on:true,scope:'groups',groups:['Video']})
  assert.throws(()=>scoped(scoped(sample)))
  assert.throws(()=>scoped({...sample,proxies:[...sample.proxies,{name:'⟦出口⟧ Video',type:'ss'}]}))
})
