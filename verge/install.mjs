import {readFileSync as read, writeFileSync as write, readdirSync, copyFileSync} from 'node:fs'
import {join,resolve} from 'node:path'
import {fileURLToPath} from 'node:url'

const target = resolve(process.argv[2] || '.')
const here = fileURLToPath(new URL('.',import.meta.url))
const page = name => join(target,'src/pages',name)
const tx = new Map()
function insert(path, anchor, text) {
  const src = tx.get(path) ?? read(path, 'utf8')
  if(src.includes(text)) return
  if(src.split(anchor).length !== 2) throw Error('不兼容的文件 '+path)
  tx.set(path,src.replace(anchor, text+anchor))
}
const nav = page('_navigation.tsx')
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
for(const [path,src] of tx) write(path,src)
copyFileSync(join(here,'exit.tsx'),page('exit.tsx'))
copyFileSync(join(here,'../chain.js'),page('exit-chain.js'))
console.log('Exit page installed')
