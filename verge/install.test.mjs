import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, writeFileSync, readFileSync, mkdirSync, rmSync, readdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const installer=fileURLToPath(new URL('./install.mjs',import.meta.url))
const upstream=process.env.VERGE_SOURCE

function snapshotDir(dir){
  return Object.fromEntries(readdirSync(dir,{recursive:true,withFileTypes:true}).filter(d=>d.isFile()).map(d=>{
    const f=join(d.parentPath,d.name)
    return [f,readFileSync(f,'utf8')]
  }))
}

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
  const initial=snapshotDir(dir)
  install()
  const first=snapshotDir(dir)
  assert.match(first[join(dir,files[1])],/Component: ExitPage/)
  assert.match(first[join(dir,files[3])],/exitView\(view\)/)
  assert.equal(Object.keys(first).length,files.length+3)
  install()
  assert.deepEqual(snapshotDir(dir),first)
  install('--remove')
  assert.deepEqual(snapshotDir(dir),initial)
})

test('install and remove cleanly handle Windows CRLF line endings', t=>{
  const dir=mkdtempSync(join(tmpdir(),'verge-exit-crlf-'))
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  const fixture={
    'package.json':'{"version":"2.6.0"}\r\n',
    'src/pages/_navigation.tsx':[
      "import DnsOutlinedIcon from '@mui/icons-material/DnsOutlined'",
      "import HomePage from './home'",
      'export const items = [',
      '  {',
      '    ...navigationItems.profiles,',
      '  },',
      ']',
    ].join('\r\n')+'\r\n',
    'src/pages/_navigation-meta.ts':'export const navigationItems = {\r\n  profiles: { path: "/profiles" },\r\n}\r\n',
    'src/services/cmds.ts':'export async function getProxyView() {\r\n  const view = {}\r\n  return view\r\n}\r\n',
    'src/locales/zh/layout.json':'{\r\n  "tabs": {\r\n        "proxies": "代理"\r\n  }\r\n}\r\n',
    'src/locales/en/layout.json':'{\r\n  "tabs": {\r\n        "proxies": "Proxies"\r\n  }\r\n}\r\n',
  }
  for(const [name,content] of Object.entries(fixture)){
    const dest=join(dir,name)
    mkdirSync(dirname(dest),{recursive:true})
    writeFileSync(dest,content,'utf8')
  }
  const install=(...args)=>execFileSync(process.execPath,[installer,dir,...args])
  const initial=snapshotDir(dir)
  install()
  const patched=snapshotDir(dir)
  assert.match(patched[join(dir,'src/pages/_navigation.tsx')],/Component: ExitPage/)
  assert.match(patched[join(dir,'src/services/cmds.ts')],/exitView\(view\)\r\n  return view\r\n\}/)
  install()
  assert.deepEqual(snapshotDir(dir),patched)
  install('--remove')
  assert.deepEqual(snapshotDir(dir),initial)
})
