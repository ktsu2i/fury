import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { toast } from "../../components/Toast";
import { fakeApi, task } from "../../test/fakes";
import { useTaskActions } from "./actions";

vi.mock("../../components/Toast", () => ({ toast: vi.fn() }));
const toastMock = vi.mocked(toast);

const err = (msg: string) => () => Response.json({ error: msg }, { status: 400 });

function setup() {
  const qc = new QueryClient();
  const invalidate = vi.spyOn(qc, "invalidateQueries");
  const wrapper = ({ children }: { children: ReactNode }) => <QueryClientProvider client={qc}>{children}</QueryClientProvider>;
  const { result } = renderHook(() => useTaskActions(), { wrapper });
  return { result, invalidate };
}

/** The undo action attached to the last toast. */
const lastAction = () => (toastMock.mock.lastCall![1] as { action: { label: string; run: () => void } }).action;

describe("useTaskActions", () => {
  beforeEach(() => toastMock.mockClear());

  it("approves one or many, offering undo", async () => {
    const api = fakeApi({ tasks: [task(1), task(2)] });
    const { result, invalidate } = setup();
    result.current.approve.mutate(["TASK-1"]);
    await waitFor(() => expect(toastMock).toHaveBeenCalledWith("Approved TASK-1", expect.anything()));
    await waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: ["fury"] }));
    result.current.approve.mutate(["TASK-1", "TASK-2"]);
    await waitFor(() => expect(toastMock).toHaveBeenLastCalledWith("Approved 2 tasks", expect.anything()));
    expect(lastAction().label).toBe("Undo");
    lastAction().run();
    await waitFor(() => expect(toastMock).toHaveBeenLastCalledWith("Undid 0 task(s)"));
    expect(api.called("POST /api/undo")).toHaveLength(1);
  });

  it("dismisses one or many with a note", async () => {
    const api = fakeApi({ tasks: [task(1), task(2)] });
    const { result } = setup();
    result.current.dismiss.mutate({ ids: ["TASK-1"], note: "dup" });
    await waitFor(() => expect(toastMock).toHaveBeenCalledWith("Dismissed TASK-1", expect.anything()));
    expect(api.called("POST /api/tasks/dismiss")[0]!.body).toEqual({ ids: ["TASK-1"], note: "dup" });
    result.current.dismiss.mutate({ ids: ["TASK-1", "TASK-2"], note: "" });
    await waitFor(() => expect(toastMock).toHaveBeenLastCalledWith("Dismissed 2 tasks", expect.anything()));
  });

  it("requeues", async () => {
    fakeApi({ tasks: [task(1), task(2)] });
    const { result } = setup();
    result.current.requeue.mutate(["TASK-1", "TASK-2"]);
    await waitFor(() => expect(toastMock).toHaveBeenCalledWith("Moved TASK-1, TASK-2 back to Todo", expect.anything()));
  });

  it("updates, toggles checklists and marks seen without toasts", async () => {
    const api = fakeApi({ tasks: [task(1)] });
    const { result } = setup();
    await result.current.update.mutateAsync({ id: "TASK-1", priority: "high" });
    expect(api.called("PATCH /api/tasks/TASK-1")[0]!.body).toEqual({ priority: "high" });
    await result.current.checklist.mutateAsync({ id: "TASK-1", index: 2, checked: true });
    expect(api.called("POST /api/tasks/TASK-1/checklist")[0]!.body).toEqual({ index: 2, checked: true });
    await result.current.seen.mutateAsync(["TASK-1"]);
    expect(api.called("POST /api/tasks/seen")[0]!.body).toEqual({ ids: ["TASK-1"], seen: true });
    expect(toastMock).not.toHaveBeenCalled();
  });

  it("shows errors", async () => {
    fakeApi(
      {},
      {
        "POST /api/tasks/approve": err("approve failed"),
        "POST /api/tasks/dismiss": err("dismiss failed"),
        "POST /api/tasks/requeue": err("requeue failed"),
        "PATCH /api/tasks/:id": err("update failed"),
        "POST /api/tasks/:id/checklist": err("checklist failed"),
      },
    );
    const { result } = setup();
    result.current.approve.mutate(["TASK-1"]);
    result.current.dismiss.mutate({ ids: ["TASK-1"], note: "" });
    result.current.requeue.mutate(["TASK-1"]);
    result.current.update.mutate({ id: "TASK-1" });
    result.current.checklist.mutate({ id: "TASK-1", index: 0, checked: true });
    for (const m of ["approve", "dismiss", "requeue", "update", "checklist"])
      await waitFor(() => expect(toastMock).toHaveBeenCalledWith(`${m} failed`, { error: true }));
  });

  it("says when there is nothing to undo", async () => {
    let msg = "nothing to undo";
    fakeApi({}, { "POST /api/undo": () => Response.json({ error: msg }, { status: 409 }) });
    const { result } = setup();
    result.current.undo.mutate();
    await waitFor(() => expect(toastMock).toHaveBeenCalledWith("Nothing to undo", { error: true }));
    msg = "boom";
    result.current.undo.mutate();
    await waitFor(() => expect(toastMock).toHaveBeenCalledWith("boom", { error: true }));
  });
});
