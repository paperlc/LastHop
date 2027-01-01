// The Go server embeds ui/dist and serves these .gz files directly (or
// inflates them for clients without Accept-Encoding: gzip), so the binary
// only carries the compressed bundle.
import { readdirSync, readFileSync, writeFileSync, unlinkSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { gzipSync } from 'node:zlib'

const dist = fileURLToPath(new URL('../dist', import.meta.url))
let raw = 0
let packed = 0

function walk(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) {
      walk(path)
      continue
    }
    const data = readFileSync(path)
    const out = gzipSync(data, { level: 9 })
    writeFileSync(path + '.gz', out)
    unlinkSync(path)
    raw += data.length
    packed += out.length
  }
}

walk(dist)
console.log(`embedded assets: ${(raw / 1024).toFixed(1)} kB -> ${(packed / 1024).toFixed(1)} kB gzip`)
