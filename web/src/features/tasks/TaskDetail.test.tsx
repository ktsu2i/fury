import { render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { fakeApi, task } from "../../test/fakes";
import { renderWithClient } from "../../test/render";
import { StatusIcon, TaskDetail } from "./TaskDetail";

const levels = ["high", "medium", "low"];
const iso = new Date().toISOString();

describe("StatusIcon", () => {
  it("draws each status", () => {
    const { container, rerender } = render(<StatusIcon status="inbox" />);
    expect(container.querySelector("span.border-dashed")).not.toBeNull();
    rerender(<StatusIcon status="in-progress" />);
    expect(container.querySelector("path")).not.toBeNull();
    rerender(<StatusIcon status="done" />);
    expect(container.querySelector("circle")).toHaveAttribute("fill", "#3FB950");
    rerender(<StatusIcon status="dismissed" />);
    expect(container.querySelector("circle")).toHaveAttribute("stroke-dasharray", "2 2");
    rerender(<StatusIcon status="todo" />);
    expect(container.querySelector("circle")).toHaveAttribute("fill", "none");
    rerender(<StatusIcon status="mystery" />);
    expect(container.querySelector("circle")).toHaveAttribute("stroke", "#8A8F98");
  });
});

describe("TaskDetail", () => {
  it("shows a loading pane, then the task", async () => {
    fakeApi({ tasks: [task(1, { title: "Fix it", repository: "acme/blog" })] });
    const { container } = renderWithClient(<TaskDetail id="TASK-1" levels={levels} footer={<button type="button">Act</button>} />);
    expect(container.querySelector("aside[aria-busy]")).not.toBeNull();
    const aside = await screen.findByRole("complementary", { name: "TASK-1 details" });
    expect(screen.getByRole("heading", { name: "Fix it" })).toBeInTheDocument();
    expect(aside).toHaveTextContent("Inbox");
    expect(aside).toHaveTextContent("LabelsNone");
    expect(aside).not.toHaveTextContent("Unseen");
    expect(aside).not.toHaveTextContent("Stalled");
    expect(aside).not.toHaveTextContent("PR");
    expect(aside).not.toHaveTextContent("Run");
    expect(aside).not.toHaveTextContent("Notes");
    expect(screen.getByRole("button", { name: "Act" })).toBeInTheDocument();
  });

  it("shows the error", async () => {
    fakeApi();
    renderWithClient(<TaskDetail id="TASK-9" levels={levels} footer={null} />);
    expect(await screen.findByText("task not found")).toBeInTheDocument();
  });

  it("shows everything a busy task has", async () => {
    const t = task(1, {
      status: "in-review",
      unseen: true,
      stalled: true,
      labels: ["type:bug"],
      body: "- [ ] step",
      pull_requests: [
        { number: 7, title: "", url: "https://x/7", state: "open", group: "needs_fixes" },
        { number: 8, title: "", url: "https://x/8", state: "open", group: "nonsense" },
        { number: 9, title: "", url: "https://x/9", state: "open" },
      ],
      run: { id: 3, task_id: "TASK-1", agent: "claude", branch: "b", state: "running", lease_expires_at: iso, started_at: iso, expired: true, session_url: "https://s" },
      notes: [
        { id: 1, body: "first", author: "kai", created_at: iso },
        { id: 2, body: "second", created_at: iso },
      ],
    });
    const api = fakeApi({ tasks: [t] });
    const { user } = renderWithClient(<TaskDetail id="TASK-1" levels={levels} footer={null} banner={(x) => <p>banner {x.id}</p>} />);
    const aside = await screen.findByRole("complementary", { name: "TASK-1 details" });
    expect(aside).toHaveTextContent("· Unseen");
    expect(aside).toHaveTextContent("Stalled");
    expect(aside).toHaveTextContent("In Review");
    expect(screen.getByText("type:bug")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /#7/ })).toHaveTextContent("#7Needs fixes");
    expect(screen.getByRole("link", { name: /#8/ })).toHaveTextContent(/^#8$/);
    expect(screen.getByText("banner TASK-1")).toBeInTheDocument();
    expect(aside).toHaveTextContent("claude · started now · running (lease expired)");
    expect(screen.getByRole("link", { name: "Session" })).toHaveAttribute("href", "https://s");
    expect(aside).toHaveTextContent("Notes 2");
    expect(aside).toHaveTextContent("now · kai");
    await user.click(screen.getByRole("checkbox"));
    await waitFor(() => expect(api.called("POST /api/tasks/TASK-1/checklist")[0]!.body).toEqual({ index: 0, checked: true }));
  });

  it("colors the run dot by state", async () => {
    const run = { id: 3, task_id: "TASK-1", agent: "claude", branch: "b", state: "running", lease_expires_at: iso, started_at: iso };
    const dot = async (o: Parameters<typeof task>[1]) => {
      fakeApi({ tasks: [task(1, o)] });
      const view = renderWithClient(<TaskDetail id="TASK-1" levels={levels} footer={null} />);
      await screen.findByText(/started/);
      const color = (screen.getByText(/started/).previousElementSibling!.previousElementSibling as HTMLElement).style.background;
      view.unmount();
      return color;
    };
    expect(await dot({ status: "in-progress", run })).toBe("rgb(63, 185, 80)");
    expect(await dot({ status: "in-progress", run: { ...run, state: "finished" }, stalled: true })).toBe("rgb(229, 72, 77)");
    expect(await dot({ status: "in-progress", run: { ...run, state: "finished" } })).toBe("rgb(138, 143, 152)");
  });

  it("shows the PR row for working statuses, and odd statuses verbatim", async () => {
    for (const status of ["in-progress", "done"]) {
      fakeApi({ tasks: [task(1, { status })] });
      const view = renderWithClient(<TaskDetail id="TASK-1" levels={levels} footer={null} />);
      expect(await screen.findByText("None yet")).toBeInTheDocument();
      view.unmount();
    }
    fakeApi({ tasks: [task(1, { status: "weird", pull_requests: [] })] });
    renderWithClient(<TaskDetail id="TASK-1" levels={levels} footer={null} />);
    expect(await screen.findByText("weird")).toBeInTheDocument();
    expect(screen.queryByText("None yet")).not.toBeInTheDocument();
  });
});
