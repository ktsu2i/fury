#!/usr/bin/env bash
# Runs the Go tests and fails unless every statement of handwritten code is
# covered. Coverage counts across packages (-coverpkg), so code exercised by
# another package's tests counts. Generated code (sqlc) is left out: its
# error branches after a successful query cannot be reached.
set -euo pipefail

profile=${COVERPROFILE:-coverage.out}
go test -race -coverpkg=./... -coverprofile="$profile" "$@" ./...

# A block appears once per test binary; it is covered if any run hit it.
uncovered=$(awk -F'[: ,]' '
  NR > 1 && $1 !~ /\/internal\/store\/sqlc\// { key = $1 ":" $2 "," $3; hits[key] += $NF }
  END { for (k in hits) if (hits[k] == 0) print k }
' "$profile" | sort)

if [[ -n $uncovered ]]; then
  echo "Statements not covered by tests:" >&2
  echo "$uncovered" >&2
  exit 1
fi
echo "Go coverage: 100% of handwritten code"
