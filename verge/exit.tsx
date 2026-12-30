import { Add, DeleteOutlined, EditOutlined } from '@mui/icons-material'
import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, IconButton,
  List, ListItem, ListItemButton, ListItemText, MenuItem, Radio, Stack,
  Switch, TextField, Tooltip, Typography,
} from '@mui/material'
import { useEffect, useState } from 'react'
import { BasePage } from '@/components/base'
import { readProfileFile, saveProfileFile } from '@/services/cmds'
import chain from './exit-chain.js?raw'

type Exit = { host: string; port: number; username: string; password?: string; protocol: string }
type State = { source: string; base: string; rows: Exit[]; on: boolean }
const begin = '// ChainPanel v1 begin\nconst chainSettings = '
const end = '// ChainPanel v1 end'
const empty: Exit = { host: '', port: 1080, username: '', password: '', protocol: 'socks5' }

function parse(source: string): State {
  const clean = source.replace(/\r\n/g, '\n')
  const [prefix, block, extra] = clean.split(begin)
  const base = block === undefined ? source : source.slice(0, source.indexOf('// ChainPanel v1 begin'))
  if (!prefix || !/\bfunction\s+main\s*\(/.test(base) || extra !== undefined) throw Error()
  if (!block) {
    if (clean.includes('ChainPanel v1')) throw Error()
    return { source, base, on: false, rows: [] }
  }
  const boundary = block.indexOf(';\n')
  if (boundary < 0 || block.slice(boundary + 2).trim() !== chain.replace(/\r\n/g, '\n').trim() + '\n\n' + end) throw Error()
  const { others = [], on, separator, ...active } = JSON.parse(block.slice(0, boundary)) as Exit & { others?: Exit[]; on: boolean; separator?: number }
  if (separator !== undefined && (separator !== 1 || !base.endsWith('\n'))) throw Error()
  return { source, base: separator ? base.slice(0, -1) : base, rows: [active, ...others], on }
}

export default function ExitPage() {
  const [state, set] = useState<State>()
  const [busy, lock] = useState(false)
  const [error, fail] = useState('')
  const [edit, select] = useState<number>()
  const [form, fill] = useState<Exit>(empty)
  const [line, paste] = useState('')
  const [invalid, warn] = useState('')
  const [remove, ask] = useState<number>()
  useEffect(() => {
    void readProfileFile('Script').then(src => set(parse(src))).catch(() => fail('无法读取全局扩展脚本'))
  }, [])

  async function save(rows: Exit[], on: boolean) {
    if (!state || busy) return
    lock(true)
    fail('')
    try {
      if (state.source !== await readProfileFile('Script')) {
        fail('脚本已被修改，请重新进入出口页')
        return
      }
      const data = JSON.stringify({ ...rows[0], on, others: rows.slice(1), separator: 1 })
      const source = state.base +
        (rows.length ? '\n' + begin + data + ';\n' + chain.trim() + '\n\n' + end + '\n' : '')
      const next = parse(source)
      if (!await saveProfileFile('Script', source)) throw Error()
      set(next)
      select(undefined)
      ask(undefined)
    } catch {
      fail('保存失败，请检查 Clash 配置和日志')
    } finally { lock(false) }
  }
  function open(i: number) {
    fill({ ...(state?.rows[i] ?? empty), password: '' })
    paste('')
    warn('')
    fail('')
    select(i)
  }
  function submit() {
    if (!state || edit === undefined) return
    const old = state.rows[edit]
    const row = { ...form, host: form.host.trim().replace(/^\[|\]$/g, '') }
    if (!row.host || !/^[a-z0-9.:-]+$/i.test(row.host) ||
        !Number.isInteger(row.port) || row.port < 1 || row.port > 65535) return warn('请检查地址和端口')
    if (old && !row.password && row.username === old.username && row.host === old.host &&
        row.protocol === old.protocol && row.port === old.port) row.password = old.password ?? ''
    if (!!row.username !== !!row.password) return warn('请同时填写账号和密码，或同时留空')
    const rows = [...state.rows]
    rows[edit] = row
    void save(rows, state.on)
  }
  const rows = state?.rows ?? []
  const active = !!state?.on
  return <BasePage title="出口">
    <Stack spacing={2} sx={{ px: 3, py: 2 }}>
      {error && <Alert severity="error">{error}</Alert>}
      <Typography variant="caption" color="text.secondary">LastHop · Verge 2.6.0 · 更新官方版前请先卸载插件</Typography>
      <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between' }}>
        <Typography variant="subtitle1">链式代理</Typography>
        <Switch checked={active} disabled={busy || !rows.length}
          onChange={(_, on) => void save(rows, on)} slotProps={{input:{'aria-label':'链式代理'}}} />
      </Stack>
      <Stack direction="row" sx={{ alignItems: 'center', justifyContent: 'space-between' }}>
        <Typography color="text.secondary">静态出口 · {rows.length}</Typography>
        <Button startIcon={<Add />} disabled={!state || busy} onClick={() => open(rows.length)}>添加出口</Button>
      </Stack>
      <List disablePadding>
        {rows.map((row, i) => <ListItem key={i} divider disablePadding secondaryAction={
          <Stack direction="row">
            <Tooltip title="编辑"><IconButton aria-label="编辑" disabled={busy} onClick={() => open(i)}><EditOutlined /></IconButton></Tooltip>
            <Tooltip title="删除"><IconButton aria-label="删除" disabled={busy} onClick={() => ask(i)}><DeleteOutlined /></IconButton></Tooltip>
          </Stack>}>
          <ListItemButton selected={active && i === 0} sx={{pr:12}} disabled={busy}
            onClick={() => void save([row, ...rows.filter((_, n) => n !== i)], true)}>
            <Radio checked={active && i === 0} tabIndex={-1} />
            <ListItemText sx={{overflowWrap:'anywhere'}} primary={row.host + ':' + row.port} secondary={row.protocol.toUpperCase()} />
          </ListItemButton>
        </ListItem>)}
      </List>
    </Stack>
    <Dialog open={edit !== undefined} onClose={() => !busy && select(undefined)} fullWidth maxWidth="xs">
      <DialogTitle>{edit === rows.length ? '添加出口' : '编辑出口'}</DialogTitle>
      <DialogContent><Stack spacing={2} sx={{pt:1}}>
        {(invalid || error) && <Alert severity="error">{invalid || error}</Alert>}
        <TextField type="password" autoComplete="off" label="整行导入" placeholder="地址:端口:账号:密码" value={line} onChange={e => {
          const value = e.target.value
          const m = value.trim().match(/^(\[[^\]]+\]|[^:]+):(\d+)(?::([^:]+):(.+))?$/)
          paste(m ? '' : value)
          if (m) fill({...form, host:m[1]!, port:Number(m[2]), username:m[3] || '', password:m[4] || ''})
        }}/>
        <TextField select label="协议" value={form.protocol} onChange={e => fill({...form,protocol:e.target.value})}>
          {['socks5','http','https'].map(p => <MenuItem key={p} value={p}>{p.toUpperCase()}</MenuItem>)}
        </TextField>
        <TextField label="地址" value={form.host} onChange={e => fill({...form,host:e.target.value})}/>
        <TextField label="端口" type="number" value={form.port} onChange={e => fill({...form,port:Number(e.target.value)})}/>
        <TextField label="账号" value={form.username} onChange={e => fill({...form,username:e.target.value})}/>
        <TextField label="密码" type="password" autoComplete="new-password" value={form.password || ''}
          placeholder={edit !== undefined && rows[edit]?.password ? '已保存，留空保留' : ''}
          onChange={e => fill({...form,password:e.target.value})}/>
      </Stack></DialogContent>
      <DialogActions><Button disabled={busy} onClick={() => select(undefined)}>取消</Button>
        <Button variant="contained" disabled={busy || !!line} onClick={submit}>保存</Button></DialogActions>
    </Dialog>
    <Dialog open={remove !== undefined} onClose={() => ask(undefined)}>
      <DialogTitle>{remove === 0 && active ? '删除当前出口并关闭链式代理？' : '删除此出口？'}</DialogTitle>
      <DialogActions><Button onClick={() => ask(undefined)}>取消</Button>
        <Button color="error" disabled={busy} onClick={() => void save(rows.filter((_, n) => n !== remove), active && remove !== 0)}>删除</Button>
      </DialogActions>
    </Dialog>
  </BasePage>
}
