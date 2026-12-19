// Sample data for `pnpm dev:mock`: enough tasks and PRs to see every status,
// PR group, label and repository without a running fury.
import type { Config } from "../src/features/config/config";
import type { PR } from "../src/features/prs/pulls";
import type { Task } from "../src/features/tasks/tasks";

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();

export const config: Config = {
  repos: ["acme/app", "acme/web"],
  priorities: { values: ["urgent", "high", "medium", "low"], default: "medium" },
  labels: [
    {
      name: "type",
      single: true,
      values: [
        { name: "bug", description: "Something is broken" },
        { name: "feature" },
        { name: "refactor" },
        { name: "docs" },
        { name: "test" },
      ],
    },
    {
      name: "area",
      single: false,
      values: [{ name: "api" }, { name: "ui" }, { name: "cli" }],
    },
  ],
  views: [
    { name: "High priority", query: "priority:urgent,high" },
    { name: "Bugs", query: "type:bug" },
  ],
};

const task = (
  n: number,
  minutes: number,
  t: Partial<Task> & Pick<Task, "title" | "repo" | "status">,
): Task => ({
  id: "TASK-" + n,
  body: "",
  notes: "",
  priority: "medium",
  labels: [],
  revision: "r1",
  updated_at: ago(minutes),
  ...t,
});

export const tasks = (): Task[] => [
  task(1, 12, {
    title: "Login fails when the session cookie has expired",
    repo: "acme/app",
    status: "inbox",
    priority: "urgent",
    labels: ["type:bug", "area:api"],
    body: "## Steps\n\n1. Sign in\n2. Wait for the cookie to expire\n3. Reload\n\nThe page shows a blank screen instead of the sign-in form.\n\n## Done when\n\n- [ ] Expired sessions redirect to sign-in\n- [ ] A test covers the redirect\n",
  }),
  task(2, 40, {
    title: "Add dark mode to the settings page",
    repo: "acme/web",
    status: "inbox",
    labels: ["type:feature", "area:ui"],
    body: "Users asked for a dark theme on the settings page.",
  }),
  task(3, 60 * 26, {
    title: "Document the export command",
    repo: "acme/cli",
    status: "inbox",
    priority: "low",
    labels: ["type:docs", "area:cli"],
  }),
  task(4, 60 * 24 * 4, {
    title: "Flaky test in the payment webhook suite",
    repo: "acme/app",
    status: "inbox",
    priority: "high",
    labels: ["type:test"],
  }),
  task(5, 90, {
    title: "Split the order service into smaller modules",
    repo: "acme/app",
    status: "todo",
    labels: ["type:refactor", "area:api"],
    body: "- [x] List the modules\n- [ ] Move pricing out\n- [ ] Move shipping out\n",
  }),
  task(6, 200, {
    title: "Show a spinner while search results load",
    repo: "acme/web",
    status: "todo",
    priority: "low",
    labels: ["type:feature", "area:ui"],
  }),
  task(7, 30, {
    title: "Retry failed uploads with backoff",
    repo: "acme/cli",
    status: "in_progress",
    priority: "high",
    labels: ["type:feature", "area:cli"],
    notes: "### 2026-12-18 10:02 · mock\nStarted with exponential backoff capped at 30s.\n",
  }),
  task(8, 300, {
    title: "Cache the dashboard queries",
    repo: "acme/web",
    status: "in_review",
    labels: ["type:refactor", "area:api"],
  }),
  task(9, 60 * 30, {
    title: "Upgrade the date library",
    repo: "acme/app",
    status: "done",
    priority: "low",
    labels: ["type:refactor"],
  }),
  task(10, 60 * 50, {
    title: "Support Internet Explorer",
    repo: "acme/web",
    status: "dismissed",
    priority: "low",
    labels: ["type:feature"],
  }),
  // Long titles, to see how the list wraps them.
  task(11, 25, {
    title:
      "Investigate why the nightly export job sometimes writes duplicate rows to the analytics warehouse after a retry, and make the retry idempotent",
    repo: "acme/app",
    status: "inbox",
    priority: "high",
    labels: ["type:bug", "area:api"],
  }),
  task(12, 120, {
    title:
      "Rework the onboarding flow so that new members can connect their repositories, pick a default view and invite teammates without leaving the first screen",
    repo: "acme/web",
    status: "todo",
    labels: ["type:feature", "area:ui"],
  }),
];

const pr = (
  repo: string,
  number: number,
  title: string,
  group: string,
  more: Partial<PR> = {},
): PR => ({
  repo,
  number,
  title,
  url: `https://github.com/${repo}/pull/${number}`,
  group,
  ci: "success",
  review: "",
  mergeable: "mergeable",
  ...more,
});

export const prs = (): PR[] => [
  pr("acme/app", 128, "Redirect expired sessions to sign-in", "ready_to_merge", {
    review: "approved",
  }),
  pr("acme/web", 64, "Cache dashboard queries", "awaiting_review", {
    review: "review required",
  }),
  pr("acme/cli", 31, "Retry uploads with backoff", "changes_needed", {
    ci: "failure",
    review: "changes requested",
  }),
  pr("acme/app", 129, "Move pricing out of the order service", "waiting_for_ci", {
    ci: "pending",
  }),
  pr("acme/app", 120, "Upgrade the date library", "in_merge_queue", {
    ci: "pending",
    review: "approved",
  }),
  pr("acme/web", 65, "Settings page dark mode", "draft", { ci: "none" }),
];
