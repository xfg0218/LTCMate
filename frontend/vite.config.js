import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          // 第三方库分块（仅包含实际安装的依赖）
          'vendor-vue': ['vue', 'vue-router', 'pinia'],
          'vendor-utils': ['axios', 'vue-i18n'],
          // 业务模块分块（按路由懒加载自动分块，此处可选性预分组）
          'biz-leads': [
            './src/views/leads/LeadListView.vue',
            './src/views/leads/LeadDetailView.vue'
          ],
          'biz-customers': [
            './src/views/customers/CustomerListView.vue',
            './src/views/customers/CustomerDetailView.vue'
          ],
          'biz-opportunities': [
            './src/views/opportunities/OpportunityBoardView.vue',
            './src/views/opportunities/OpportunityDetailView.vue'
          ],
          'biz-contracts': [
            './src/views/contracts/ContractListView.vue',
            './src/views/contracts/ContractDetailView.vue'
          ],
          'biz-projects': [
            './src/views/projects/ProjectListView.vue',
            './src/views/projects/ProjectDetailView.vue'
          ]
        }
      }
    },
    chunkSizeWarningLimit: 1000
  }
})
