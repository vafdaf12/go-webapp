import solid from "@solidjs/vite-plugin";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [solid()],
  server: {
    port: 3000,
    strictPort: true,
    proxy: {
      "/api": "http://localhost:8080",
    },
  },
});
