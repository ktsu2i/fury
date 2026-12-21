// Sample data for `pnpm dev:mock`: enough tasks and PRs to see every status,
// PR group, label and repository without a running fury, plus the edge cases
// real data brings (no repository, labels or priorities fury.yaml does not
// define, long Markdown, non-ASCII text, repositories missing from repos:).
import type { Config } from "../src/features/config/config";
import type { PR } from "../src/features/prs/pulls";
import type { FullTask as Task } from "../src/features/tasks/tasks";

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();

export const config: Config = {
  // acme/cli and acme/legacy are left out on purpose: tasks and PRs may name
  // a repository that fury.yaml does not list.
  repos: [
    "acme/app",
    "acme/web",
    "acme/infra",
    "acme/mobile-ios",
    "acme-platform-engineering/observability-pipeline",
  ],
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
      values: [
        { name: "api" },
        { name: "ui", description: "Anything a user sees" },
        { name: "cli" },
        { name: "infra" },
        { name: "mobile" },
        { name: "security", description: "Report privately before fixing" },
        { name: "performance" },
        { name: "accessibility" },
      ],
    },
    {
      name: "effort",
      single: true,
      values: [{ name: "s" }, { name: "m" }, { name: "l" }, { name: "xl" }],
    },
  ],
  views: [
    { name: "High priority", query: "priority:urgent,high" },
    { name: "Bugs", query: "type:bug" },
    { name: "My UI work", query: "area:ui,accessibility -status:in_review" },
    { name: "Shipped", query: "status:done sort:updated" },
    { name: "Everything closed", query: "is:closed" },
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
    notes: "### 2026-12-18 10:02\nStarted with exponential backoff capped at 30s.\n",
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
  // No repository, no labels: a note jotted down before deciding where it goes.
  task(13, 3, {
    title: "Think about a weekly digest email",
    repo: "",
    status: "inbox",
    labels: null,
  }),
  // Labels and a priority that fury.yaml does not define, as hand-edited files may have.
  task(14, 60 * 5, {
    title: "Remove the old feature flag service",
    repo: "acme/legacy",
    status: "todo",
    priority: "someday",
    labels: ["type:chore", "team:platform", "area:api"],
  }),
  // Every label group at once, including several values of a multi-value group.
  task(15, 45, {
    title: "Audit color contrast and focus order on the checkout screens",
    repo: "acme/mobile-ios",
    status: "in_progress",
    priority: "urgent",
    labels: [
      "type:bug",
      "area:ui",
      "area:mobile",
      "area:accessibility",
      "area:security",
      "area:performance",
      "effort:xl",
    ],
  }),
  // Non-ASCII text.
  task(16, 60 * 3, {
    title: "決済画面のエラーメッセージを日本語に翻訳する",
    repo: "acme/web",
    status: "todo",
    priority: "high",
    labels: ["type:feature", "area:ui", "effort:s"],
    body: "## 背景\n\n英語のままのエラーメッセージが残っている。\n\n- [x] 文言を洗い出す\n- [ ] 翻訳を依頼する\n- [ ] 🎌 表示を確認する\n",
  }),
  task(17, 60 * 8, {
    title: 'Escape `<script>` & "quotes" in task titles — and émoji 🚀',
    repo: "acme/web",
    status: "inbox",
    labels: ["type:bug", "area:security"],
  }),
  // A long body that uses most of Markdown.
  task(18, 15, {
    title: "Move the deploy pipeline to the new runners",
    repo: "acme/infra",
    status: "in_progress",
    priority: "high",
    labels: ["type:refactor", "area:infra", "effort:l"],
    body: [
      "## Why",
      "",
      "The old runners are **end of life** in March and _cost twice as much_. See [the runbook](https://example.com/runbook) and ~~the old plan~~.",
      "",
      "## Plan",
      "",
      "1. Build images on the new runners",
      "2. Run both in parallel for a week",
      "   - compare durations",
      "   - compare flakiness",
      "3. Switch over",
      "",
      "## Checklist",
      "",
      "- [x] Request runner quota",
      "- [x] Port the build job",
      "- [ ] Port the deploy job",
      "  - [ ] staging",
      "  - [ ] production",
      "- [ ] Delete the old runners",
      "",
      "```yaml",
      "# Not a checklist item, even though it looks like one:",
      "# - [ ] inside a code fence",
      "runs-on: [self-hosted, linux, x64]",
      "steps:",
      "  - uses: actions/checkout@v4",
      "```",
      "",
      "| Job    | Old  | New  |",
      "| ------ | ---- | ---- |",
      "| build  | 9m   | 4m   |",
      "| deploy | 6m   | 6m   |",
      "",
      "> Keep the old runners until production has run green for three days.",
      "",
      "Inline `code`, a very-long-unbroken-identifier-that-should-wrap-somewhere-instead-of-overflowing-the-detail-pane_and_keep_going_for_a_while, and a URL: https://example.com/a/very/long/path/that/goes/on/and/on?with=query&params=too",
      "",
      "---",
      "",
      "### Open questions",
      "",
      "* Do we keep ARM builds?",
      "* Who owns the runner images?",
      "",
    ].join("\n"),
    notes: [
      "### 2026-12-15 09:12",
      "Quota approved for 40 runners.",
      "### 2026-12-16 14:40",
      "Build job ported; it is 2x faster.",
      "### 2026-12-18 17:05",
      "Deploy job blocked on a secret that only exists on the old runners.",
      "",
    ].join("\n"),
  }),
  // Every checklist item done.
  task(19, 60 * 2, {
    title: "Rotate the staging database password",
    repo: "acme/infra",
    status: "in_review",
    priority: "urgent",
    labels: ["area:infra", "area:security", "effort:s"],
    body: "- [x] Generate a new password\n- [x] Update the secret store\n- [x] Restart the services\n",
  }),
  task(20, 60 * 6, {
    title: "Trace spans are dropped when the collector restarts",
    repo: "acme-platform-engineering/observability-pipeline",
    status: "in_review",
    priority: "high",
    labels: ["type:bug", "area:infra", "area:performance"],
  }),
  task(21, 60 * 24 * 2, {
    title: "Push notifications arrive twice on iOS 18",
    repo: "acme/mobile-ios",
    status: "todo",
    priority: "urgent",
    labels: ["type:bug", "area:mobile"],
  }),
  task(22, 60 * 24 * 9, {
    title: "Add a --json flag to every list command",
    repo: "acme/cli",
    status: "todo",
    labels: ["type:feature", "area:cli", "effort:m"],
  }),
  task(23, 60 * 24 * 40, {
    title: "Write a test for the CSV importer's encoding detection",
    repo: "acme/app",
    status: "inbox",
    priority: "low",
    labels: ["type:test", "effort:s"],
  }),
  task(24, 60 * 24 * 400, {
    title: "Evaluate replacing the queue with a managed service",
    repo: "acme/infra",
    status: "inbox",
    priority: "low",
    labels: ["area:infra"],
    body: "Parked since last year.",
  }),
  // Closed tasks spread over Today, Yesterday, This week and Earlier.
  task(25, 5, {
    title: "Fix the typo on the pricing page",
    repo: "acme/web",
    status: "done",
    priority: "low",
    labels: ["type:bug", "area:ui", "effort:s"],
  }),
  task(26, 60 * 28, {
    title: "Ship the CLI completion scripts",
    repo: "acme/cli",
    status: "done",
    labels: ["type:feature", "area:cli"],
  }),
  task(27, 60 * 24 * 3, {
    title: "Add rate limiting to the public API",
    repo: "acme/app",
    status: "done",
    priority: "high",
    labels: ["type:feature", "area:api", "area:security"],
  }),
  task(28, 60 * 24 * 20, {
    title: "Migrate the logs to the new bucket",
    repo: "acme/infra",
    status: "done",
    labels: ["area:infra"],
  }),
  task(29, 60 * 3, {
    title: "Rewrite the app in another framework",
    repo: "acme/web",
    status: "dismissed",
    labels: ["type:refactor"],
    notes: "### 2026-12-19 08:00\nNot worth it; the current one is fine.\n",
  }),
  task(30, 60 * 24 * 12, {
    title: "Duplicate of TASK-1",
    repo: "acme/app",
    status: "dismissed",
    priority: "urgent",
    labels: ["type:bug"],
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
  body: "",
  url: `https://github.com/${repo}/pull/${number}`,
  group,
  ci: "success",
  review: "",
  mergeable: "mergeable",
  // Scattered so that each sort gives a different order.
  created_at: ago((((number * 7919) % 900) + 60) * 60),
  updated_at: ago(((number * 131) % 2000) + 3),
  ...more,
});

export const prs = (): PR[] => [
  pr("acme/app", 128, "Redirect expired sessions to sign-in", "ready_to_merge", {
    review: "approved",
    body: "<!-- Describe the change and how it was tested. -->\n\n## Summary\n\nExpired sessions now land on the sign-in page instead of a blank 401.\n\n- Keeps the original path in `?next=`\n- Clears the stale cookie\n\n## Test plan\n\n- [x] Unit tests\n- [ ] Tried on staging",
  }),
  pr("acme/web", 64, "Cache dashboard queries", "awaiting_review", {
    review: "review_required",
  }),
  pr("acme/cli", 31, "Retry uploads with backoff", "changes_needed", {
    ci: "failure",
    review: "changes_requested",
  }),
  pr("acme/app", 129, "Move pricing out of the order service", "waiting_for_ci", {
    ci: "pending",
  }),
  pr("acme/app", 120, "Upgrade the date library", "in_merge_queue", {
    ci: "pending",
    review: "approved",
  }),
  pr("acme/web", 65, "Settings page dark mode", "draft", { ci: "none" }),
  // Each reason a PR lands in changes_needed on its own.
  pr("acme/web", 70, "Translate checkout error messages", "changes_needed", {
    review: "approved",
    mergeable: "conflicting",
  }),
  pr("acme/infra", 412, "Port the build job to the new runners", "changes_needed", {
    ci: "failure",
  }),
  pr("acme/mobile-ios", 9, "Fix duplicate push notifications", "changes_needed", {
    review: "changes_requested",
  }),
  // GitHub has not computed mergeability yet.
  pr("acme/infra", 415, "Rotate staging database credentials", "awaiting_review", {
    mergeable: "unknown",
  }),
  pr("acme/app", 131, "Add rate limiting headers to API responses", "awaiting_review", {
    ci: "none",
  }),
  pr("acme/app", 132, "Bump dependencies", "ready_to_merge", {
    ci: "none",
    review: "approved",
  }),
  pr("acme/mobile-ios", 10, "Audit focus order on checkout", "draft", {
    ci: "failure",
    mergeable: "conflicting",
  }),
  pr("acme/mobile-ios", 8, "Improve VoiceOver labels", "draft", { ci: "pending" }),
  pr(
    "acme-platform-engineering/observability-pipeline",
    2048,
    "Buffer spans on disk while the collector restarts so that nothing is dropped during rolling deploys of the tracing stack",
    "waiting_for_ci",
    { ci: "pending", review: "approved" },
  ),
  pr("acme/legacy", 7, "Remove the feature flag service", "in_merge_queue", {
    ci: "success",
    review: "approved",
  }),
  pr("acme/web", 71, "Löschen: Unicode im Titel — 日本語も 🚀", "awaiting_review"),
  // A group this Web UI does not know, as a newer fury might send.
  pr("acme/app", 133, "Revert the session redirect", "blocked", { ci: "none" }),
];
