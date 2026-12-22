#!/usr/bin/env node
import { execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { cachePath, REPO_ROOT, resolveStorageRoot, runsPath } from './debug/paths.mjs'
import { createTemporaryFiles } from './debug/temporary-files.mjs'

if (process.platform !== 'linux' || process.arch !== 'x64') {
  console.error('This build requires Linux x86_64.')
  process.exit(1)
}

const ARCH_PACKAGES = 'base-devel, gcc, pkgconf, go, nodejs, pnpm, gtk3, webkit2gtk-4.1, libsecret'
const root = resolveStorageRoot()
const temps = createTemporaryFiles(root)
const output = runsPath(root, 'linux-client')
const goCache = cachePath(root, 'go-build')
if (process.argv.length !== 2) {
  console.error('Usage: node scripts/build-linux.mjs')
  process.exit(1)
}

const directory = temps.create('build-linux', process.pid)
const env = {
  ...process.env, TMPDIR: directory, GOTMPDIR: directory, GOCACHE: goCache,
  CGO_ENABLED: '1', GOOS: 'linux', GOARCH: 'amd64',
  REIMS_GO_DATA_ROOT: path.join(directory, 'data'), REIMS_GO_LOCATION_FILE: path.join(directory, 'location.json'),
  REIMS_GO_FIRST_RUN: '', REIMS_CTL_CONFIG_DIR: path.join(directory, 'ctl-config'),
  REIMS_CTL_DATA_DIR: path.join(directory, 'ctl-data'),
}
const read = (command, args) => execFileSync(command, args, { cwd: REPO_ROOT, env, encoding: 'utf8', timeout: 30000 }).trim()
const run = (command, args) => execFileSync(command, args, { cwd: REPO_ROOT, env, stdio: 'inherit' })

function prependEnv(name, dir) {
  env[name] = env[name] ? `${dir}${path.delimiter}${env[name]}` : dir
}

function commandWorks(command, args) {
  try { read(command, args); return true }
  catch { return false }
}

// A normal Arch install uses the system Go and webkit2gtk-4.1 packages.
// This checkout can also build from the local caches created when those
// packages were unavailable, without requiring the caller's shell to export them.
const localGoBin = path.join(REPO_ROOT, '.debug', 'cache', 'go-toolchain', 'bin')
if (!commandWorks('go', ['version']) && fs.existsSync(path.join(localGoBin, 'go'))) {
  prependEnv('PATH', localGoBin)
}
const webkitPrefix = path.join(REPO_ROOT, '.debug', 'cache', 'webkit2gtk-4.1', 'root', 'usr')
const webkitPc = path.join(webkitPrefix, 'lib', 'pkgconfig')
const sysrootLib = path.join(REPO_ROOT, '.debug', 'cache', 'linux-runtime', 'sysroot', 'usr', 'lib')
if (!systemWebKitInstalled() && fs.existsSync(path.join(webkitPc, 'webkit2gtk-4.1.pc'))) {
  prependEnv('PKG_CONFIG_PATH', webkitPc)
  prependEnv('LD_LIBRARY_PATH', path.join(webkitPrefix, 'lib'))
}

function systemWebKitInstalled() {
  const saved = env.PKG_CONFIG_PATH
  delete env.PKG_CONFIG_PATH
  const installed = commandWorks('pkg-config', ['--exists', 'webkit2gtk-4.1'])
  if (saved) env.PKG_CONFIG_PATH = saved
  return installed
}

function cacheWebKitRPath() {
  try {
    const libdir = read('pkg-config', ['--variable=libdir', 'webkit2gtk-4.1'])
    if (!libdir.startsWith(webkitPrefix)) return ''
  } catch {
    return ''
  }
  // $ORIGIN is resolved from the installed binary directory. Linked worktrees
  // write that binary under the shared storage root, which may not be REPO_ROOT.
  const paths = [originRelative(output, path.join(webkitPrefix, 'lib'))]
  if (fs.existsSync(sysrootLib)) paths.push(originRelative(output, sysrootLib))
  return paths.join(':')
}

function originRelative(fromDir, target) {
  const rel = path.relative(fromDir, target).split(path.sep).join('/')
  return rel === '' ? '$ORIGIN' : `$ORIGIN/${rel}`
}

function missingTools() {
  const missing = []
  for (const [tool, args] of [['go', ['version']], ['pnpm', ['--version']], ['pkg-config', ['--version']], ['gcc', ['--version']]]) {
    try { console.log(tool, read(tool, args).split('\n')[0]) }
    catch { missing.push(tool) }
  }
  for (const lib of ['gtk+-3.0', 'webkit2gtk-4.1', 'libsecret-1']) {
    try { console.log(lib, read('pkg-config', ['--modversion', lib])) }
    catch {
      if (lib === 'webkit2gtk-4.1') {
        try { console.log('webkit2gtk-4.0', read('pkg-config', ['--modversion', 'webkit2gtk-4.0'])) }
        catch { missing.push('webkit2gtk-4.1') }
      } else missing.push(lib === 'gtk+-3.0' ? 'gtk3' : 'libsecret')
    }
  }
  return missing
}

function verifyClient(client) {
  if (!fs.existsSync(client)) throw new Error(`Client binary was not written: ${client}`)
  fs.accessSync(client, fs.constants.X_OK)
  const version = fs.readFileSync(path.join(REPO_ROOT, 'internal/version/version.go'), 'utf8').match(/var Version = "(v[^"]+)"/)?.[1]
  const verifyEnv = { ...env }
  delete verifyEnv.LD_LIBRARY_PATH
  const actual = execFileSync(client, ['version'], { cwd: REPO_ROOT, env: verifyEnv, encoding: 'utf8', timeout: 30000 }).trim()
  if (!version || actual !== `reims-go ${version}`) throw new Error(`Unexpected version: ${actual}, expected ${version}`)
  console.log(`Verified ${actual}`)
}

try {
  for (const dir of [output, goCache]) fs.mkdirSync(dir, { recursive: true })
  const missing = missingTools()
  if (missing.length) {
    throw new Error(`Missing ${missing.join(', ')}. On Arch install: ${ARCH_PACKAGES}`)
  }
  run('pnpm', ['--dir', 'frontend', '--store-dir', cachePath(root, 'pnpm-store'), 'install', '--frozen-lockfile'])
  run('pnpm', ['--dir', 'frontend', 'run', 'build'])
  const client = path.join(directory, 'reims-go')
  const buildArgs = ['build', '-trimpath', '-tags', 'desktop,production,webkit2_41']
  const rpath = cacheWebKitRPath()
  if (rpath) buildArgs.push('-ldflags', `-extldflags=-Wl,-rpath,${rpath}`)
  buildArgs.push('-o', client, '.')
  run('go', buildArgs)
  const binary = path.join(output, 'reims-go')
  fs.renameSync(client, binary)
  fs.rmSync(path.join(output, 'reims-go.bin'), { force: true })
  verifyClient(binary)
  temps.close(directory)
  console.log(`Native Linux client: ${binary}`)
  console.log('The client build does not install a VM runtime. Install a trusted Linux runtime into the user data directory.')
} catch (error) {
  console.error(`Linux build failed: ${error.message}\nBuild directory retained: ${directory}`)
  process.exitCode = 1
}
