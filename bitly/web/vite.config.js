import react from '@vitejs/plugin-react'
import http from 'node:http'
import { defineConfig } from 'vite'

function shortCodeProxy() {
  return {
    name: 'short-code-proxy',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        if (/^\/[a-zA-Z0-9]{2,10}$/.test(req.url)) {
          const proxyReq = http.request(
            { hostname: 'localhost', port: 8081, path: req.url, method: 'GET', headers: req.headers },
            (proxyRes) => {
              res.writeHead(proxyRes.statusCode, proxyRes.headers);
              proxyRes.pipe(res);
            },
          );
          proxyReq.on('error', () => next());
          proxyReq.end();
          return;
        }
        next();
      });
    },
  };
}

export default defineConfig({
  plugins: [react(), shortCodeProxy()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8081',
      '/health': 'http://localhost:8081',
    },
  },
})
