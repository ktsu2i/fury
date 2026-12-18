import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";

// In development, API requests go to a running `fury browser --no-open`.
const api = process.env.FURY_API ?? "http://127.0.0.1:4747";

// Tests import route files directly; the router plugin's code splitting would
// move route components into virtual modules that coverage cannot map back.
const test = !!process.env.VITEST;

export default defineConfig({
  plugins: [...(test ? [] : [tanstackRouter({ target: "react", autoCodeSplitting: true })]), react(), tailwindcss()],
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
});
