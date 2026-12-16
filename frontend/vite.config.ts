import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  server: {
    // Cognito only accepts this callback URL, so never move to another port
    port: 5173,
    strictPort: true,
    // account and security: docker compose, or `kubectl port-forward` to the cluster
    proxy: {
      "/api": { target: "http://localhost:8080", rewrite: (path) => path.replace(/^\/api/, "") },
      "/signer": { target: "http://localhost:8081", rewrite: (path) => path.replace(/^\/signer/, "") },
    },
  },
});
