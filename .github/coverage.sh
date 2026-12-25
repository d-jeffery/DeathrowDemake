#!/usr/bin/env bash
# Checks the test coverage in cover.out, and writes coverage.json for the
# README's coverage shield. Run it from the root of the repo, after:
#   go test -coverpkg=./... -coverprofile=cover.out ./...
set -euo pipefail

# For the rules and AI only: drawing and input need a window.
minimum=${MINIMUM:-95}

total() { go tool cover -func="$1" | awk '/^total:/ { sub("%", "", $3); print $3 }'; }
at_least() { awk -v got="$1" -v min="$2" 'BEGIN { exit !(got != "" && got + 0 >= min + 0) }'; }

grep -E '^mode:|/internal/(sim|ai)/' cover.out > rules.out
all=$(total cover.out)
rules=$(total rules.out)

tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}" <<END
| Code | Coverage | Minimum |
|---|---|---|
| Rules and AI | $rules% | $minimum% |
| Everything | $all% | none |
END

color=red
if at_least "$all" 75; then
  color=brightgreen
elif at_least "$all" 50; then
  color=yellow
fi
printf '{"schemaVersion": 1, "label": "coverage", "message": "%s%%", "color": "%s"}\n' "$all" "$color" > coverage.json

if ! at_least "$rules" "$minimum"; then
  echo "::error::Rules and AI coverage is $rules%, below the minimum of $minimum%."
  exit 1
fi
