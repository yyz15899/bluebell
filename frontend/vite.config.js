import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      // 开发时把 /api 转发给 Go 后端，前端就不用处理后端跨域(CORS)问题
      // ws: true 让 websocket 接口(/api/v1/ws 聊天室)也能被代理
      '/api': {
        target: process.env.BLUEBELL_API_TARGET || 'http://127.0.0.1:8080',
        changeOrigin: true,
        ws: true,
        // 后端 coder/websocket 会校验 Origin（浏览器带的是 5173 端口，和后端不一致会被拒），
        // 代理转发 websocket 时把 Origin 头去掉
        configure: (proxy) => {
          proxy.on('proxyReqWs', (proxyReq) => {
            proxyReq.removeHeader('origin')
          })
        },
      },
    },
  },
})
