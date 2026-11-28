#!/usr/bin/env bash
# Every English doc must have a Russian pair (*.ru.md) and vice versa.
set -euo pipefail
status=0
while IFS= read -r f; do
  case "$f" in
    *.ru.md) pair="${f%.ru.md}.md" ;;
    LICENSE.md|CHANGELOG.md|AGENTS.md) continue ;;
    *) pair="${f%.md}.ru.md" ;;
  esac
  if [[ ! -f "$pair" ]]; then
    echo "missing translation pair: $f -> $pair"
    status=1
  fi
done < <(git ls-files '*.md' ':!:.github/**')
exit $status
