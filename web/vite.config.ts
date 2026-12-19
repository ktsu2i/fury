import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { mockApi } from "./mock/api.ts";

const api = process.env.FURY_API ?? "http://127.0.0.1:4747";

export default defineConfig(({ mode }) => ({
  plugins: [react(), tailwindcss(), ...(mode === "mock" ? [mockApi()] : [])],
  server: {
    port: 5173,
    proxy:
      mode === "mock"
        ? undefined
        : {
            "/api": {
              target: api,
              changeOrigin: true,
              // fury refuses writes from other origins; this page is its own.
              configure: (proxy) =>
                proxy.on("proxyReq", (req) => {
                  if (req.getHeader("origin")) req.setHeader("origin", api);
                }),
            },
          },
  },
  build: { outDir: "dist", emptyOutDir: false, sourcemap: false },
  test: {
    environment: "happy-dom",
    setupFiles: ["src/test/setup.ts"],
    coverage: {
      provider: "istanbul",
      include: ["src/**/*.{ts,tsx}"],
      exclude: ["src/**/*.gen.ts", "src/test/**", "src/**/*.test.{ts,tsx}"],
      thresholds: { 100: true },
    },
  },
}));
