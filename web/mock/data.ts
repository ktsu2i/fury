// Sample data for `pnpm dev:mock`: enough tasks and PRs to see every status,
// PR group, label and repository without a running fury.
import type { Config } from "../src/features/config/config";
import type { PR } from "../src/features/prs/pulls";
import type { Task } from "../src/features/tasks/tasks";

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();

export const config: Config = {
  repos: ["acme/app", "acme/web", "acme/cli"],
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
  // Inbox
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
  task(3, 75, {
    title: "CSV export drops rows with commas in the name",
    repo: "acme/cli",
    status: "inbox",
    priority: "high",
    labels: ["type:bug", "area:cli"],
  }),
  task(4, 60 * 5, {
    title: "Rate limit the password reset endpoint",
    repo: "acme/app",
    status: "inbox",
    priority: "high",
    labels: ["type:feature", "area:api"],
  }),
  task(5, 60 * 26, {
    title: "Document the export command",
    repo: "acme/cli",
    status: "inbox",
    priority: "low",
    labels: ["type:docs", "area:cli"],
  }),
  task(6, 60 * 30, {
    title: "Avatar upload ignores the image orientation",
    repo: "acme/web",
    status: "inbox",
    labels: ["type:bug", "area:ui"],
  }),
  task(7, 60 * 24 * 4, {
    title: "Flaky test in the payment webhook suite",
    repo: "acme/app",
    status: "inbox",
    priority: "high",
    labels: ["type:test"],
  }),
  // Todo
  task(8, 90, {
    title: "Split the order service into smaller modules",
    repo: "acme/app",
    status: "todo",
    labels: ["type:refactor", "area:api"],
    body: "- [x] List the modules\n- [ ] Move pricing out\n- [ ] Move shipping out\n",
  }),
  task(9, 200, {
    title: "Show a spinner while search results load",
    repo: "acme/web",
    status: "todo",
    priority: "low",
    labels: ["type:feature", "area:ui"],
  }),
  task(10, 60 * 6, {
    title: "Paginate the audit log API",
    repo: "acme/app",
    status: "todo",
    priority: "high",
    labels: ["type:feature", "area:api"],
  }),
  task(11, 60 * 9, {
    title: "Add a --dry-run flag to sync",
    repo: "acme/cli",
    status: "todo",
    labels: ["type:feature", "area:cli"],
  }),
  task(12, 60 * 20, {
    title: "Keyboard focus is lost after closing a dialog",
    repo: "acme/web",
    status: "todo",
    priority: "high",
    labels: ["type:bug", "area:ui"],
  }),
  task(13, 60 * 28, {
    title: "Cover the invoice PDF renderer with tests",
    repo: "acme/app",
    status: "todo",
    priority: "low",
    labels: ["type:test", "area:api"],
  }),
  task(14, 60 * 48, {
    title: "Write a migration guide for v3",
    repo: "acme/web",
    status: "todo",
    labels: ["type:docs"],
  }),
  task(15, 60 * 72, {
    title: "Replace the hand-written config parser",
    repo: "acme/cli",
    status: "todo",
    priority: "low",
    labels: ["type:refactor", "area:cli"],
  }),
  // In progress
  task(16, 30, {
    title: "Retry failed uploads with backoff",
    repo: "acme/cli",
    status: "in_progress",
    priority: "high",
    labels: ["type:feature", "area:cli"],
    notes: "### 2026-12-18 10:02 · mock\nStarted with exponential backoff capped at 30s.\n",
  }),
  task(17, 50, {
    title: "Move pricing out of the order service",
    repo: "acme/app",
    status: "in_progress",
    labels: ["type:refactor", "area:api"],
  }),
  task(18, 60 * 3, {
    title: "Redesign the empty state of the project list",
    repo: "acme/web",
    status: "in_progress",
    priority: "low",
    labels: ["type:feature", "area:ui"],
  }),
  task(19, 60 * 7, {
    title: "Webhook signatures fail with rotated secrets",
    repo: "acme/app",
    status: "in_progress",
    priority: "urgent",
    labels: ["type:bug", "area:api"],
  }),
  // In review
  task(20, 20, {
    title: "Redirect expired sessions to sign-in",
    repo: "acme/app",
    status: "in_review",
    priority: "urgent",
    labels: ["type:bug", "area:api"],
  }),
  task(21, 300, {
    title: "Cache the dashboard queries",
    repo: "acme/web",
    status: "in_review",
    labels: ["type:refactor", "area:api"],
  }),
  task(22, 60 * 8, {
    title: "Shell completion for zsh and fish",
    repo: "acme/cli",
    status: "in_review",
    priority: "low",
    labels: ["type:feature", "area:cli"],
  }),
  task(23, 60 * 22, {
    title: "Translate the onboarding screens",
    repo: "acme/web",
    status: "in_review",
    labels: ["type:feature", "area:ui"],
  }),
  // Done
  task(24, 60 * 30, {
    title: "Upgrade the date library",
    repo: "acme/app",
    status: "done",
    priority: "low",
    labels: ["type:refactor"],
  }),
  task(25, 60 * 34, {
    title: "Fix the broken link in the README",
    repo: "acme/cli",
    status: "done",
    priority: "low",
    labels: ["type:docs"],
  }),
  task(26, 60 * 40, {
    title: "Show the build number in the footer",
    repo: "acme/web",
    status: "done",
    labels: ["type:feature", "area:ui"],
  }),
  task(27, 60 * 60, {
    title: "Timeouts in the search API under load",
    repo: "acme/app",
    status: "done",
    priority: "high",
    labels: ["type:bug", "area:api"],
  }),
  task(28, 60 * 80, {
    title: "Add end-to-end tests for checkout",
    repo: "acme/web",
    status: "done",
    labels: ["type:test", "area:ui"],
  }),
  // Dismissed
  task(29, 60 * 50, {
    title: "Support Internet Explorer",
    repo: "acme/web",
    status: "dismissed",
    priority: "low",
    labels: ["type:feature"],
  }),
  task(30, 60 * 90, {
    title: "Rewrite the CLI in another language",
    repo: "acme/cli",
    status: "dismissed",
    priority: "low",
    labels: ["type:refactor", "area:cli"],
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
  pr("acme/cli", 34, "Fix the CSV quoting in export", "ready_to_merge", {
    review: "approved",
  }),
  pr("acme/web", 64, "Cache dashboard queries", "needs_my_review", {
    review: "review required",
  }),
  pr("acme/web", 66, "Translate the onboarding screens", "needs_my_review", {
    review: "review required",
  }),
  pr("acme/cli", 33, "Shell completion for zsh and fish", "needs_my_review", {
    review: "review required",
  }),
  pr("acme/cli", 31, "Retry uploads with backoff", "needs_fixes", {
    ci: "failure",
    review: "changes requested",
  }),
  pr("acme/app", 131, "Rotate webhook secrets without downtime", "needs_fixes", {
    review: "changes requested",
    mergeable: "conflicting",
  }),
  pr("acme/app", 129, "Move pricing out of the order service", "waiting_for_ci", {
    ci: "pending",
  }),
  pr("acme/web", 67, "Empty state for the project list", "waiting_for_ci", {
    ci: "pending",
  }),
  pr("acme/app", 120, "Upgrade the date library", "queued_to_merge", {
    ci: "pending",
    review: "approved",
  }),
  pr("acme/web", 65, "Settings page dark mode", "draft", { ci: "none" }),
  pr("acme/app", 132, "Paginate the audit log API", "draft", { ci: "none" }),
];
