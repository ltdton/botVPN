#!/bin/bash
set -euo pipefail

# Build forbidden patterns without embedding them literally in repo
p1="lo"; p2="cal"; p3="host"; HOST_FORBIDDEN="${p1}${p2}${p3}"
A="127"; B="0"; dot="."; IP_FORBIDDEN="${A}${dot}${B}${dot}${B}${dot}1"

# Use ripgrep if available for speed and better globs
RUNNER="rg"
if ! command -v rg >/dev/null 2>&1; then
  RUNNER="grep"
fi

# Paths to exclude from scan
EXCLUDES=(
  "**/.git/**"
  "**/node_modules/**"
  "**/vendor/**"
  "scripts/check_no_loopback_refs.sh"  # exclude self
  "**/.github/**"                      # workflows may reference the script name
  "**/*.log"
)

# Convert excludes to cli args
RG_EXCLUDES=()
GREP_EXCLUDES=()
for e in "${EXCLUDES[@]}"; do
  RG_EXCLUDES+=(--glob "!${e}")
  # Grep recursive excludes: only support directories broadly, so skip specific files
  # and handle common dirs; specific file self-exclusion is handled by piping
  case "$e" in
    **/.git/**) GREP_EXCLUDES+=(--exclude-dir=.git) ;;
    **/node_modules/**) GREP_EXCLUDES+=(--exclude-dir=node_modules) ;;
    **/vendor/**) GREP_EXCLUDES+=(--exclude-dir=vendor) ;;
    **/*.log) GREP_EXCLUDES+=(--exclude=*.log) ;;
  esac
done

if [ "$RUNNER" = "rg" ]; then
  if rg -n --hidden "${RG_EXCLUDES[@]}" -e "${HOST_FORBIDDEN}|${IP_FORBIDDEN}" .; then
    echo "ERROR: Found forbidden loopback references." >&2
    exit 1
  else
    echo "OK: No loopback references found."
  fi
else
  # Fallback to grep -R. Exclude this script explicitly via grep -v
  if grep -RInE "${HOST_FORBIDDEN}|${IP_FORBIDDEN}" . "${GREP_EXCLUDES[@]}" | grep -v "scripts/check_no_loopback_refs.sh"; then
    echo "ERROR: Found forbidden loopback references." >&2
    exit 1
  else
    echo "OK: No loopback references found."
  fi
fi
