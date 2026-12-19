import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  return {
    server: {
      port: 5173,
      strictPort: true,
      proxy: {
        '/v1': { target: env.GO_API_TARGET || 'http://localhost:3000', changeOrigin: true },
      },
    },
  }
})
