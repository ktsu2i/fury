package config

// InitTemplate is the fury.yaml written by fury init.
const InitTemplate = `# fury configuration, shared by every repository
# repos: repositories to manage, as owner/name (github.com) or a git remote.
# Listed repositories can be named with --repo and get their pull requests
# synced without a local checkout. A repository you run fury in is added on
# its own, listed or not.
repos: []
#  - owner/name

# labels: labels for tasks, written as group:value (e.g. type:bug)
labels:
  type:
    description: Kind of task
    single: true
    values:
      - name: bug
        description: Fix a defect
      - name: feature
        description: New functionality
      - name: refactor
        description: Restructure without changing behavior
      - name: test
        description: Add or improve tests
      - name: docs
        description: Documentation
      - name: deps
        description: Dependency updates

# priorities: highest first; claim takes tasks in this order
priorities:
  values: [high, medium, low]
  default: medium

# views: saved queries shown in the Web UI sidebar
views:
  - name: Unseen inbox
    query: status:inbox is:unseen

# pr_sync: how often fury browser syncs pull requests with GitHub (2m to 5m)
pr_sync:
  interval: 3m

# template: the body used when fury task create is given none
# template: |
#   ## Problem
#
#   ## Acceptance criteria
`
