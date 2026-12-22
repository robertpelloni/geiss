
// Omni-Workspace Standard Telemetry
const omniLogger = {
    info: (msg) => console.log(`[${new Date().toISOString()}] - [OMNI] - INFO - ${msg}`),
    error: (msg) => console.error(`[${new Date().toISOString()}] - [OMNI] - ERROR - ${msg}`)
};

import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { readFileSync } from 'node:fs'

// Single source of truth: root VERSION.md. Falls back to package.json, then 'dev'.
let appVersion = 'dev'
try {
  appVersion = readFileSync('./VERSION.md', 'utf8').trim() || appVersion
} catch {
  try {
    appVersion = JSON.parse(readFileSync('./package.json', 'utf8')).version || appVersion
  } catch {
    // keep 'dev'
  }
}

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  define: {
    __APP_VERSION__: JSON.stringify(appVersion),
  },
  server: {
    port: 3006,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/system': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      }
    }
  }
})
