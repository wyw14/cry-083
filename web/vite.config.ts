import { defineConfig, loadEnv, type UserConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

function dependencyChunk(moduleId: string): string | undefined {
  if (!moduleId.includes('node_modules')) return undefined
  if (moduleId.includes('element-plus')) return 'operator-controls'
  if (moduleId.includes('vue') || moduleId.includes('pinia')) return 'vue-runtime'
  return 'dependencies'
}

function qualityConsole(mode: string): UserConfig {
  const environment = loadEnv(mode, process.cwd(), 'SIGNALGUARD_')
  const apiEndpoint = environment.SIGNALGUARD_API || 'http://localhost:8080'
  return {
    plugins: [vue()],
    define: { __QUALITY_WINDOW__: JSON.stringify(environment.SIGNALGUARD_WINDOW || '24h') },
    server: {
      host: '0.0.0.0',
      port: 5173,
      strictPort: true,
      proxy: { '/api': { target: apiEndpoint, changeOrigin: false } },
    },
    build: {
      sourcemap: false,
      rollupOptions: { output: { manualChunks: dependencyChunk } },
    },
    test: { environment: 'jsdom', include: ['tests/**/*.test.ts'] },
  }
}

export default defineConfig(({ mode }) => qualityConsole(mode))
