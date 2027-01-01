#!/usr/bin/env bats
# shellcheck disable=SC2154  # bats sets BATS_TEST_DIRNAME, BATS_TEST_TMPDIR, status, output

setup() {
  script="$BATS_TEST_DIRNAME/check-module-path.sh"
  cd "$BATS_TEST_TMPDIR" || return 1
  write_repo example.com/tool/v3 3.1.0
}

write_repo() {
  local module=$1 version=$2
  printf 'module %s\n\ngo 1.27.5\n' "$module" > go.mod
  printf '{\n  ".": "%s"\n}\n' "$version" > .release-please-manifest.json
  printf '      - -X %s/cli.Version={{.Version}}\n' "$module" > .goreleaser.yaml
  {
    printf '  LDFLAGS: -s -w -X %s/cli.Version={{.VERSION}}\n' "$module"
    printf '  MOCKSBR_LDFLAGS: -s -w -X main.Version={{.VERSION}}\n'
  } > Taskfile.yaml
}

@test "passes when the path and release majors match" {
  run "$script"
  [[ "$status" -eq 0 ]]
}

@test "passes when the path is ahead of the release" {
  write_repo example.com/tool/v4 3.9.0
  run "$script"
  [[ "$status" -eq 0 ]]
}

@test "fails when the release major is ahead of the path" {
  write_repo example.com/tool/v3 4.0.0
  run "$script"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"cannot be released as v4"* ]]
}

@test "compares majors as numbers" {
  write_repo example.com/tool/v9 10.0.0
  run "$script"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"cannot be released as v10"* ]]
}

@test "treats a path without a suffix as v1" {
  write_repo example.com/tool 1.4.0
  run "$script"
  [[ "$status" -eq 0 ]]

  write_repo example.com/tool 2.0.0
  run "$script"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"cannot be released as v2"* ]]
}

@test "fails when either file stamps another module path" {
  local file
  for file in .goreleaser.yaml Taskfile.yaml; do
    write_repo example.com/tool/v3 3.1.0
    sed 's|example.com/tool/v3|tool|' "$file" > stale && mv stale "$file"
    run "$script"
    [[ "$status" -eq 1 ]]
    [[ "$output" == *"$file: -X must set example.com/tool/v3/cli.Version"* ]]
  done
}

@test "fails when the stamp is missing" {
  echo 'builds: []' > .goreleaser.yaml
  run "$script"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *".goreleaser.yaml"*"found: nothing"* ]]
}

@test "fails when the manifest has no version" {
  echo '{}' > .release-please-manifest.json
  run "$script"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"no version found"* ]]
}

@test "fails when go.mod has no module directive" {
  echo 'go 1.27.5' > go.mod
  run "$script"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"no module directive"* ]]
}
