import fs from 'fs'
import path from 'path'

const toPascalCase = (str) => {
  return str.replace(/(^\w|-\w)/g, clearAndUpper)
}

const clearAndUpper = (text) => {
  return text.replace(/-/, '').toUpperCase()
}

// 递归获取目录下所有的 .vue 文件
const getAllVueFiles = (dir, fileList = []) => {
  if (!fs.existsSync(dir)) return fileList
  const files = fs.readdirSync(dir)
  files.forEach((file) => {
    const filePath = path.join(dir, file)
    if (fs.statSync(filePath).isDirectory()) {
      getAllVueFiles(filePath, fileList)
    } else if (filePath.endsWith('.vue')) {
      fileList.push(filePath)
    }
  })
  return fileList
}

// 从 .vue 文件内容中提取组件名称
const extractComponentName = (fileContent) => {
  const regex = /defineOptions\(\s*{\s*name:\s*["']([^"']+)["']/
  const match = fileContent.match(regex)
  return match ? match[1] : null
}

// Vite 插件定义
const vueFilePathPlugin = (outputFilePath) => {
  let root
  const generatePathNameMap = () => {
    const vueFiles = [
      ...getAllVueFiles(path.join(root, 'src/view')),
      ...getAllVueFiles(path.join(root, 'src/plugin'))
    ]
    const pathNameMap = vueFiles.reduce((acc, filePath) => {
      const content = fs.readFileSync(filePath, 'utf-8')
      const componentName = extractComponentName(content)
      let relativePath = '/' + path.relative(root, filePath).replace(/\\/g, '/')
      acc[relativePath] =
        componentName || toPascalCase(path.basename(filePath, '.vue'))
      return acc
    }, {})
    const outputContent = JSON.stringify(pathNameMap, null, 2)
    if (!fs.existsSync(outputFilePath) || fs.readFileSync(outputFilePath, 'utf-8') !== outputContent) {
      fs.writeFileSync(outputFilePath, outputContent)
    }
  }

  return {
    name: 'vue-file-path-plugin',
    configResolved(resolvedConfig) {
      root = resolvedConfig.root
    },
    buildStart() {
      generatePathNameMap()
    },
    configureServer(server) {
      const watchDirs = [
        path.join(root, 'src/view'),
        path.join(root, 'src/plugin')
      ]
      const onVueChange = (filePath) => {
        if (!filePath.endsWith('.vue')) return
        if (watchDirs.some((d) => filePath.startsWith(d + path.sep))) {
          generatePathNameMap()
        }
      }
      server.watcher.on('add', onVueChange)
      server.watcher.on('unlink', onVueChange)
      server.watcher.on('change', onVueChange)
    }
  }
}

export default vueFilePathPlugin
