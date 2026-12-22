import esbuild from 'esbuild'
import http from 'node:http'
import { readFile } from 'node:fs/promises'
import { existsSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { request as httpRequest } from 'node:http'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(__dirname, '..')
const PORT = 5173
const BACKEND = 'http://localhost:8080'
const DIST = path.join(ROOT, 'dist')
const PUBLIC = path.join(ROOT, 'public')

const ctx = await esbuild.context({
    entryPoints: [path.join(ROOT, 'src/main.jsx')],
    bundle: true,
    outdir: DIST,
    format: 'esm',
    target: ['es2020'],
    jsx: 'automatic',
    sourcemap: true,
    loader: { '.js': 'jsx', '.jsx': 'jsx', '.css': 'css' },
    define: { 'process.env.NODE_ENV': '"development"' },
    absWorkingDir: ROOT,
})
await ctx.watch()
console.log('[esbuild] watching…')

const server = http.createServer(async (req, res) => {
    const url = new URL(req.url, `http://localhost:${PORT}`)

    if (
        url.pathname.startsWith('/api') ||
        url.pathname.startsWith('/uploads') ||
        url.pathname.startsWith('/health')
    ) {
        return proxy(req, res, url)
    }

    if (url.pathname !== '/' && !url.pathname.endsWith('.html')) {
        const distFp = path.join(DIST, url.pathname)
        const pubFp = path.join(PUBLIC, url.pathname)
        const fp = existsSync(distFp) ? distFp : existsSync(pubFp) ? pubFp : null
        if (fp) {
            const data = await readFile(fp)
            res.writeHead(200, { 'Content-Type': mime(fp) })
            res.end(data)
            return
        }
    }

    const html = await readFile(path.join(ROOT, 'index.html'))
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' })
    res.end(html)
})

server.listen(PORT, () => console.log(`[dev] http://localhost:${PORT}`))

function mime(p) {
    if (p.endsWith('.js')) return 'application/javascript'
    if (p.endsWith('.css')) return 'text/css'
    if (p.endsWith('.webmanifest')) return 'application/manifest+json'
    if (p.endsWith('.map')) return 'application/json'
    if (p.endsWith('.svg')) return 'image/svg+xml'
    if (p.endsWith('.png')) return 'image/png'
    if (p.endsWith('.jpg') || p.endsWith('.jpeg')) return 'image/jpeg'
    if (p.endsWith('.webp')) return 'image/webp'
    return 'application/octet-stream'
}

function proxy(req, res, url) {
    const target = new URL(BACKEND)
    const opts = {
        hostname: target.hostname,
        port: target.port,
        path: url.pathname + url.search,
        method: req.method,
        headers: { ...req.headers, host: target.host },
    }
    const proxied = httpRequest(opts, (pres) => {
        res.writeHead(pres.statusCode, pres.headers)
        pres.pipe(res)
    })
    proxied.on('error', (e) => {
        res.writeHead(502)
        res.end('bad gateway: ' + e.message)
    })
    req.pipe(proxied)
}
