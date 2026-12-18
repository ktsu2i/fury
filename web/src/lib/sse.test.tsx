import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import { FakeEventSource } from "../test/fakes";
import { useLiveUpdates } from "./sse";

function setup() {
  const qc = new QueryClient();
  const invalidate = vi.spyOn(qc, "invalidateQueries").mockResolvedValue();
  const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
  const view = renderHook(() => useLiveUpdates(), { wrapper });
  return { ...view, invalidate, es: FakeEventSource.instances[0]! };
}

describe("useLiveUpdates", () => {
  it("refetches everything once a burst of changes settles", () => {
    vi.useFakeTimers();
    const { es, invalidate } = setup();
    expect(es.url).toBe("/api/events");
    es.emit("change");
    es.emit("change");
    vi.advanceTimersByTime(79);
    expect(invalidate).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(invalidate).toHaveBeenCalledExactlyOnceWith({ queryKey: ["fury"] });
  });

  it("refetches everything after a reconnect", () => {
    const { es, invalidate } = setup();
    es.emit("hello");
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["fury"] });
  });

  it("closes the stream and drops a pending refetch on unmount", () => {
    vi.useFakeTimers();
    const { es, invalidate, unmount } = setup();
    es.emit("change");
    unmount();
    vi.advanceTimersByTime(100);
    expect(es.closed).toBe(true);
    expect(invalidate).not.toHaveBeenCalled();
  });
});
