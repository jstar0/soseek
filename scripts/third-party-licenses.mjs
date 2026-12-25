// Prints the licenses of the code inside the released programs: the Go standard
// library, the Go modules, and what the web console is built from. Run
// build-web.sh first, so that its packages are installed.
import { execFileSync } from 'node:child_process'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const run = (cwd, env, cmd, ...args) => execFileSync(cmd, args, { cwd: join(root, cwd), env: { ...process.env, ...env }, encoding: 'utf8', maxBuffer: 1 << 26 }).trim()
const isLicense = (name) => /^(licen[sc]e|copying|notice)/i.test(name)
const texts = new Map() // license text to the names it covers
const add = (name, text) => texts.set(text.trim(), [...(texts.get(text.trim()) ?? []), name])
const addFolder = (name, folder) => {
  const files = existsSync(folder) ? readdirSync(folder).filter(isLicense) : []
  for (const file of files) add(files.length > 1 ? `${name} (${file})` : name, readFileSync(join(folder, file), 'utf8'))
  return files.length > 0
}

const goroot = run('.', {}, 'go', 'env', 'GOROOT')
const goVersion = run('.', {}, 'go', 'env', 'GOVERSION')
// Homebrew keeps the license one folder above.
if (!addFolder(`Go standard library ${goVersion}`, goroot) && !addFolder(`Go standard library ${goVersion}`, dirname(goroot))) throw Error('No license found for Go')
const modules = new Set(['darwin', 'linux', 'windows'].flatMap((GOOS) =>
  run('.', { GOOS }, 'go', 'list', '-deps', '-f', '{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}', './cmd/...').split('\n').filter(Boolean)))
for (const line of [...modules].sort()) {
  const [path, version, folder] = line.split('\t')
  if (!addFolder(`${path} ${version}`, folder)) throw Error(`No license found for ${path}`)
}

// Tailwind is a build tool, but its base styles end up in the console.
const packages = [...Object.values(JSON.parse(run('web', {}, 'pnpm', 'licenses', 'list', '--prod', '--json'))).flat(),
  ...Object.values(JSON.parse(run('web', {}, 'pnpm', 'licenses', 'list', '--dev', '--json'))).flat().filter((p) => p.name === 'tailwindcss')]
  .filter((p) => !p.name.startsWith('@types/') && p.name !== 'csstype') // types only
  .sort((a, b) => (a.name < b.name ? -1 : 1))
if (!packages.some((p) => p.name === 'react') || !packages.some((p) => p.name === 'tailwindcss')) throw Error('The web packages are not installed')
for (const p of packages) for (const [i, folder] of p.paths.entries()) {
  const name = `${p.name} ${p.versions[i]}`
  if (addFolder(name, folder)) continue
  const { license, author } = JSON.parse(readFileSync(join(folder, 'package.json'), 'utf8'))
  if (license !== 'MIT') throw Error(`No license found for ${name}`)
  add(name, mit(typeof author === 'string' ? author : author?.name ?? `the authors of ${p.name}`))
}
add('shadcn/ui, adapted in web/src/components/ui', mit('2023 shadcn'))

console.log('soseek contains the following software. Each part stays under its own license.')
for (const [text, names] of texts) console.log(`\n${'='.repeat(78)}\n${names.join('\n')}\n${'-'.repeat(78)}\n\n${text}`)

function mit(holder) {
  return `MIT License

Copyright (c) ${holder}

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.`
}
