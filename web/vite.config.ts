import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { mockApi } from "./mock/api.ts";

// In development, API requests go to a running `fury browser --no-open`;
// `pnpm dev:mock` answers them from sample data in memory instead.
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
    environment: "jsdom",
    setupFiles: ["src/test/setup.ts"],
    coverage: {
      provider: "v8",
      include: ["src/**/*.{ts,tsx}"],
      // Generated code and the test helpers themselves.
      exclude: ["src/**/*.gen.ts", "src/test/**", "src/**/*.test.{ts,tsx}"],
      thresholds: { 100: true },
    },
  },
}));
