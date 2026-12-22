import http from 'node:http'
import { readFile } from 'node:fs/promises'
import { existsSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(__dirname, '..')
const DIST = path.join(ROOT, 'dist')
const PORT = 4173

const server = http.createServer(async (req, res) => {
    const url = new URL(req.url, `http://localhost:${PORT}`)
    if (url.pathname !== '/') {
        const fp = path.join(DIST, url.pathname)
        if (existsSync(fp)) {
            const data = await readFile(fp)
            res.writeHead(200, { 'Content-Type': mime(fp) })
            res.end(data)
            return
        }
    }
    const html = await readFile(path.join(DIST, 'index.html'))
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' })
    res.end(html)
})

server.listen(PORT, () => console.log(`[preview] http://localhost:${PORT}`))

function mime(p) {
    if (p.endsWith('.js')) return 'application/javascript'
    if (p.endsWith('.css')) return 'text/css'
    if (p.endsWith('.webmanifest')) return 'application/manifest+json'
    if (p.endsWith('.map')) return 'application/json'
    if (p.endsWith('.svg')) return 'image/svg+xml'
    if (p.endsWith('.png')) return 'image/png'
    if (p.endsWith('.jpg') || p.endsWith('.jpeg')) return 'image/jpeg'
    return 'application/octet-stream'
}
