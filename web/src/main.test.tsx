import { it, expect, vi } from "vite-plus/test";
it("mounts the application at the document root", async () => {
  const render = vi.fn();
  vi.doMock("react-dom/client", () => ({ createRoot: () => ({ render }) }));
  await import("./main");
  expect(render).toHaveBeenCalledOnce();
});
