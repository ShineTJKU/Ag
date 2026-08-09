import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    AutoImport({
      imports: ['vue', 'vue-router', 'pinia', '@vueuse/core'],
      dts: 'src/auto-imports.d.ts',
      eslintrc: {
        enabled: true
      }
    }),
    Components({
      dts: 'src/components.d.ts'
    })
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    host: '0.0.0.0',
    allowedHosts: ['localhost', '127.0.0.1', 'host.docker.internal', 'console-web', 'aegisdrive-qbft-console-web'],
    port: 5173,
    proxy: {
      '/api': {
        target: process.env.VITE_API_PROXY_TARGET || process.env.PROXY_API_TARGET || 'http://127.0.0.1:8000',
        changeOrigin: true,
      },
      '/gateway': {
        target: process.env.VITE_GATEWAY_PROXY_TARGET || process.env.PROXY_GATEWAY_TARGET || 'http://127.0.0.1:8200',
        changeOrigin: true,
      },
      '/simulator': {
        target: process.env.VITE_SIMULATOR_PROXY_TARGET || process.env.PROXY_SIMULATOR_TARGET || 'http://127.0.0.1:8400',
        changeOrigin: true,
      },
    },
  },
  optimizeDeps: {
    esbuildOptions: {
      target: 'esnext'
    }
  },
  css: {
    preprocessorOptions: {
      scss: {
        api: 'modern'
      },
      sass: {
        api: 'modern'
      }
    }
  },
  build: {
    target: 'esnext',
    rollupOptions: {
      output: {
        manualChunks: {
          three: ['three'],
          echarts: ['echarts'],
          vendor: ['vue', 'vue-router', 'pinia']
        }
      }
    }
  }
})
