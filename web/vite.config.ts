import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";

// In development, API requests go to a running `fury browser --no-open`.
const api = process.env.FURY_API ?? "http://127.0.0.1:4747";

export default defineConfig({
  plugins: [tanstackRouter({ target: "react", autoCodeSplitting: true }), react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: api,
        changeOrigin: true,
      },
    },
  },
  build: { outDir: "dist", emptyOutDir: false, sourcemap: false },
  test: { environment: "node" },
});
