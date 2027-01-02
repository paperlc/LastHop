import test from 'node:test'
import assert from 'node:assert/strict'
import { exitView } from './exit-view.ts'

function node(name, id, type, delay) {
  return { name, recordId: id, type, source:{kind:'core',proxyName:name}, history:[{delay}] }
}
const sample = {
  standalone:['leaf','hop','direct'],
  records:{
    leaf:node('Japan','leaf','Socks5',310),
    hop:node('⟦前置⟧ Japan','hop','AnyTLS',90),
    direct:node('DIRECT','direct','Direct',0),
  },
  groups:[{name:'Auto',members:[{kind:'node',name:'Japan',recordId:'leaf'}]}],
  global:{members:[{kind:'group',name:'Auto'},{kind:'node',name:'⟦前置⟧ Japan',recordId:'hop'}]},
}
test('show original transport while retaining end-to-end delay',()=>{
  const v=exitView(structuredClone(sample))
  assert.equal(v.records.leaf.type,'AnyTLS')
  assert.equal(v.records.leaf.history[0].delay,310)
  assert.deepEqual(v.global.members,[{kind:'group',name:'Auto'}])
  assert.deepEqual(v.standalone,['leaf','direct'])
  assert.deepEqual(v.groups,sample.groups)
  assert.equal(v.records.hop,undefined)
})
test('unpaired names and provider records are left alone',()=>{
  for (const kind of ['provider','core']){
    const v=structuredClone(sample)
    v.records.hop.source.kind=kind
    if(kind==='core')v.records.leaf.type='Trojan'
    assert.deepEqual(exitView(structuredClone(v)),v)
  }
})
test('scoped group exit nodes stay visible',()=>{
  const v={
    standalone:['exit'],
    records:{exit:node('⟦出口⟧ AI','exit','Socks5',200)},
    groups:[],
    global:{members:[]},
  }
  assert.deepEqual(exitView(structuredClone(v)),v)
})
