import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'

const transform = new Function('chainSettings','main', readFileSync(new URL('./chain.js',import.meta.url),'utf8')+';return main')
const run = (input,on=true,protocol='socks5') => transform({
  host:'192.0.2.1', port:1080, protocol, on
}, c=>c)(structuredClone(input))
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
test('standalone panel script parses',()=>{
  const html=readFileSync(new URL('./index.html',import.meta.url),'utf8')
  new Function(html.split('<script>')[1].split('</script>')[0])
})
