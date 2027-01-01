#!/usr/bin/env bash

# Enable xtrace if the DEBUG environment variable is set
if [[ ${DEBUG-} =~ ^(1|yes|true)$ ]]; then
  set -o xtrace # Trace the execution of the script (debug)
fi

set -o errexit  # Exit on most errors (see the manual)
set -o nounset  # Disallow expansion of unset variables
set -o pipefail # Use last non-zero exit code in a pipeline

readonly MANIFEST=.release-please-manifest.json
readonly STAMPED_FILES=(.goreleaser.yaml Taskfile.yaml)

module_path() {
  awk '$1 == "module" { print $2; exit }' go.mod
}

module_major() {
  if [[ $1 =~ /v([0-9]+)$ ]]; then
    echo "${BASH_REMATCH[1]}"
  else
    echo 1
  fi
}

manifest_major() {
  sed -nE 's/^[[:space:]]*"\.":[[:space:]]*"([0-9]+)\..*/\1/p' "$MANIFEST"
}

# The path may be ahead: a breaking change moves it before the release.
check_major() {
  local module=$1 path_major release_major
  path_major=$(module_major "$module")
  release_major=$(manifest_major)
  if [[ -z "$release_major" ]]; then
    echo "$MANIFEST: no version found for package \".\"" >&2
    return 1
  fi
  if ((path_major < release_major)); then
    echo "go.mod: module $module cannot be released as v$release_major;" \
      "change its path to end in /v$release_major and update every import" >&2
    return 1
  fi
}

# The linker silently ignores -X for a package that does not exist.
check_stamp() {
  local file=$1 want="$2/cli.Version" targets
  targets=$(sed -nE 's/.*-X ([^ =]*cli\.Version)=.*/\1/p' "$file")
  if [[ "$targets" != "$want" ]]; then
    echo "$file: -X must set $want exactly once, found: ${targets:-nothing}" >&2
    return 1
  fi
}

main() {
  local module file status=0
  module=$(module_path)
  if [[ -z "$module" ]]; then
    echo "go.mod: no module directive found" >&2
    exit 1
  fi
  check_major "$module" || status=1
  for file in "${STAMPED_FILES[@]}"; do
    check_stamp "$file" "$module" || status=1
  done
  exit "$status"
}

# Invoke main with args if not sourced (https://stackoverflow.com/a/28776166/8787985)
if ! (return 0 2> /dev/null); then
  main "$@"
fi
