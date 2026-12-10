import { viteLogo } from './src/core/config'
import Banner from 'vite-plugin-banner'
import * as path from 'path'
import { loadEnv } from 'vite'
import vuePlugin from '@vitejs/plugin-vue'
import VueFilePathPlugin from './vitePlugin/componentName/index.js'
import UnoCSS from '@unocss/vite'

export default ({ mode }) => {
  const env = loadEnv(mode, process.cwd())
  viteLogo(env)

  const alias = {
    '@': path.resolve(import.meta.dirname, './src'),
    vue$: 'vue/dist/vue.runtime.esm-bundler.js'
  }

  const base = '/'
  const root = './'
  const outDir = 'dist'

  return {
    base,
    root,
    publicDir: 'public',
    resolve: {
      alias
    },
    css: {
      preprocessorOptions: {
        scss: {
          api: 'modern-compiler'
        }
      }
    },
    server: {
      open: false,
      port: Number(env.VITE_CLI_PORT || 5173),
      proxy: {
        [env.VITE_BASE_API || '/api']: {
          target: `${env.VITE_BASE_PATH || 'http://127.0.0.1'}:${env.VITE_SERVER_PORT || 8888}`,
          changeOrigin: true,
          ws: true
        }
      }
    },
    build: {
      manifest: false,
      sourcemap: false,
      outDir,
      target: 'es2022',
      rolldownOptions: {
        output: {
          entryFileNames: 'assets/uc-[name].[hash].js',
          chunkFileNames: 'assets/uc-[name].[hash].js',
          assetFileNames: 'assets/uc-[name].[hash].[ext]'
        }
      }
    },
    plugins: [
      vuePlugin(),
      [Banner('\n ultimateController Admin \n')],
      VueFilePathPlugin('./src/pathInfo.json'),
      UnoCSS()
    ]
  }
}
