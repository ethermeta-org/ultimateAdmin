import fs from 'node:fs'
import path from 'node:path'

const srcDir = path.resolve(import.meta.dirname, 'dist')
const dstDir = path.resolve(import.meta.dirname, '../server/webdist/dist')

if (!fs.existsSync(srcDir)) {
  throw new Error(`missing build output: ${srcDir}`)
}
function syncDir(src, dst) {
  fs.mkdirSync(dst, { recursive: true })
  const srcEntries = new Set(fs.readdirSync(src))
  for (const entry of fs.readdirSync(dst, { withFileTypes: true })) {
    if (!srcEntries.has(entry.name)) {
      fs.rmSync(path.join(dst, entry.name), { recursive: true, force: true })
    }
  }
  for (const entry of fs.readdirSync(src, { withFileTypes: true })) {
    const srcPath = path.join(src, entry.name)
    const dstPath = path.join(dst, entry.name)
    if (entry.isDirectory()) {
      if (fs.existsSync(dstPath) && !fs.statSync(dstPath).isDirectory()) {
        fs.rmSync(dstPath, { recursive: true, force: true })
      }
      syncDir(srcPath, dstPath)
    } else if (entry.isFile()) {
      const srcBuf = fs.readFileSync(srcPath)
      const same =
        fs.existsSync(dstPath) &&
        fs.statSync(dstPath).isFile() &&
        Buffer.compare(srcBuf, fs.readFileSync(dstPath)) === 0
      if (!same) {
        fs.writeFileSync(dstPath, srcBuf)
      }
    }
  }
}

syncDir(srcDir, dstDir)
console.log(`Synced web dist -> ${dstDir}`)
