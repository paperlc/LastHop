import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, writeFileSync, readFileSync, mkdirSync, rmSync, readdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const installer=fileURLToPath(new URL('./install.mjs',import.meta.url))
const upstream=process.env.VERGE_SOURCE
test('install twice, then remove without changing the original tree', {skip:!upstream}, t=>{
  const dir=mkdtempSync(join(tmpdir(),'verge-exit-test-'))
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  const files=['package.json','src/pages/_navigation.tsx','src/pages/_navigation-meta.ts','src/services/cmds.ts','src/locales/zh/layout.json','src/locales/en/layout.json']
  for(const name of files){
    const src=execFileSync('git',['show','HEAD:'+name],{cwd:upstream})
    const dest=join(dir,name)
    mkdirSync(dirname(dest),{recursive:true})
    writeFileSync(dest,src)
  }
  const install=(...args)=>execFileSync(process.execPath,[installer,dir,...args])
  const snapshot=()=>Object.fromEntries(readdirSync(dir,{recursive:true,withFileTypes:true}).filter(d=>d.isFile()).map(d=>{
    const f=join(d.parentPath,d.name)
    return [f,readFileSync(f,'utf8')]
  }))
  const initial=snapshot()
  install()
  const first=snapshot()
  assert.match(first[join(dir,files[1])],/Component: ExitPage/)
  assert.match(first[join(dir,files[3])],/exitView\(view\)/)
  assert.equal(Object.keys(first).length,files.length+3)
  install()
  assert.deepEqual(snapshot(),first)
  install('--remove')
  assert.deepEqual(snapshot(),initial)
})
