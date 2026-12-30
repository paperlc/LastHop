import {readFileSync as read, writeFileSync as write, readdirSync, existsSync, unlinkSync} from 'node:fs'
import {join,resolve} from 'node:path'
import {fileURLToPath} from 'node:url'

const remove = process.argv.includes('--remove')
const target = resolve(process.argv.slice(2).find(v=>v!=='--remove') || '.')
const here = fileURLToPath(new URL('.',import.meta.url))
if (!existsSync(join(target,'src/pages/_navigation.tsx')) ||
    JSON.parse(read(join(target,'package.json'),'utf8')).version !== '2.6.0') {
  throw Error('请选择 Clash Verge Rev 2.6.0 源码目录')
}
const page = name => join(target,'src/pages',name)
const tx = new Map()
function insert(path, anchor, text) {
  const src = tx.get(path) ?? read(path, 'utf8')
  const eol = src.includes('\r\n') ? '\r\n' : '\n'
  const matchAnchor = anchor.replace(/\n/g, eol)
  const matchText = text.replace(/\n/g, eol)
  if(remove) {
    if(src.includes(matchText)) tx.set(path,src.replace(matchText,''))
    return
  }
  if(src.includes(matchText)) return
  if(src.split(matchAnchor).length !== 2) throw Error('不兼容的文件 '+path)
  tx.set(path,src.replace(matchAnchor, matchText+matchAnchor))
}
const nav = page('_navigation.tsx')
const cmds = join(target,'src/services/cmds.ts')
insert(cmds, 'export async function getProxyView()', "import { exitView } from './exit-view'\n\n")
insert(cmds, '  return view\n}', '  exitView(view)\n')
insert(nav, "import DnsOutlinedIcon", "import ExitToAppOutlinedIcon from '@mui/icons-material/ExitToAppOutlined'\n")
insert(nav, "import HomePage", "import ExitPage from './exit'\n")
insert(nav, '  {\n    ...navigationItems.profiles,', `  {
    ...navigationItems.exit,
    icon: [<ExitToAppOutlinedIcon key="mui" />, <ExitToAppOutlinedIcon key="svg" />],
    Component: ExitPage,
  },
`)
insert(page('_navigation-meta.ts'),'  profiles: {', "  exit: { label: 'layout.components.navigation.tabs.exit', path: '/exit' },\n")
const locales = join(target,'src/locales')
for(const d of readdirSync(locales,{withFileTypes:true})){
  if(!d.isDirectory())continue
  const path = join(locales,d.name,'layout.json')
  const label = d.name.startsWith('zh') ? '出 口' : 'Exit'
  insert(path, '        "proxies":', '        "exit": "'+label+'",\n')
}
const owned = [
  ['exit.tsx',page('exit.tsx')],
  ['exit-view.ts',join(target,'src/services/exit-view.ts')],
  ['../core/chain.js',page('exit-chain.js')],
]
for(const [file,path] of owned) {
  const data = read(join(here,file),'utf8')
  if (existsSync(path)) {
    if (read(path,'utf8') !== data) throw Error('文件有其他更改，已取消操作：'+path)
    if (remove) tx.set(path,null)
  } else if (!remove) tx.set(path,data)
}
for(const [path,src] of tx) {
  if (src === null) unlinkSync(path)
  else write(path,src)
}
console.log(remove ? 'Exit page removed' : 'Exit page installed')
