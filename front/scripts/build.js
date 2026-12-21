import esbuild from 'esbuild'
import { rmSync, cpSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(__dirname, '..')
const DIST = path.join(ROOT, 'dist')

rmSync(DIST, { recursive: true, force: true })

await esbuild.build({
    entryPoints: [path.join(ROOT, 'src/main.jsx')],
    bundle: true,
    outdir: DIST,
    format: 'esm',
    target: ['es2020'],
    jsx: 'automatic',
    minify: true,
    sourcemap: true,
    loader: { '.js': 'jsx', '.jsx': 'jsx', '.css': 'css' },
    define: { 'process.env.NODE_ENV': '"production"' },
    absWorkingDir: ROOT,
})

cpSync(path.join(ROOT, 'index.html'), path.join(DIST, 'index.html'))

console.log('build done →', DIST)