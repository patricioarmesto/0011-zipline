import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// En `npm run dev` hacemos de nginx contra el compose, que escucha en :3000.
const target = 'http://localhost:3000'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: { '/api': target, '/hubs': target, '/deliveries': target, '/drones': target, '/ws': { target, ws: true } },
  },
})
