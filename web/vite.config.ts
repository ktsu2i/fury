import { defineConfig, lazyPlugins } from "vite-plus";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { mockApi } from "./mock/api.ts";

const api = process.env.FURY_API ?? "http://127.0.0.1:4747";

export default defineConfig(({ mode }) => ({
  fmt: {
    ignorePatterns: ["dist/**", "coverage/**", "pnpm-lock.yaml"],
  },
  lint: {
    plugins: ["typescript", "unicorn", "oxc", "react", "import", "vitest"],
    categories: {
      correctness: "error",
      suspicious: "error",
      perf: "error",
    },
    env: {
      browser: true,
      es2024: true,
    },
    rules: {
      // The automatic JSX runtime needs no React import.
      "react/react-in-jsx-scope": "off",
      // Side-effect imports load CSS and test matchers.
      "import/no-unassigned-import": "off",
      // Test helpers sit next to the test that reads them.
      "unicorn/consistent-function-scoping": "off",
      // vi.fn() is typed by where it is passed.
      "vitest/require-mock-type-parameters": "off",
      // An effect returns a cleanup only when it has subscribed to something.
      "typescript/consistent-return": "off",
      "vite-plus/prefer-vite-plus-imports": "error",
    },
    ignorePatterns: ["dist/**", "coverage/**"],
    options: {
      typeAware: true,
      typeCheck: true,
    },
    jsPlugins: [
      {
        name: "vite-plus",
        specifier: "vite-plus/oxlint-plugin",
      },
    ],
  },
  plugins: lazyPlugins(() => [react(), tailwindcss(), ...(mode === "mock" ? [mockApi()] : [])]),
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
      exclude: ["src/**/*.gen.ts", "src/test/**", "src/**/*.test.{ts,tsx}"],
      thresholds: { 100: true },
    },
  },
}));
