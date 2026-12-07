#!/usr/bin/env bash
# Tests for version.sh. Run: scripts/release/version_test.sh
set -uo pipefail

SCRIPT="$(cd "$(dirname "$0")" && pwd)/version.sh"
failures=0

expect() {
  local want="$1"; shift
  local got
  got="$("$SCRIPT" "$@" 2>/dev/null)"
  if [[ "$got" == "$want" ]]; then
    echo "ok   $* -> ${want:-<nothing>}"
  else
    echo "FAIL $* -> got '$got', want '$want'"
    failures=$((failures + 1))
  fi
}

expect_error() {
  if "$SCRIPT" "$@" >/dev/null 2>&1; then
    echo "FAIL $* -> expected an error"
    failures=$((failures + 1))
  else
    echo "ok   $* -> error"
  fi
}

# bump-type
expect major bump-type 'feat!: remove v3.1-RC3 (#237)'
expect major bump-type 'fix(golang)!: rename package'
expect major bump-type $'fix: drop field\n\nBREAKING CHANGE: field removed'
expect major bump-type $'fix: drop field\n\nDetails.\n\nRefs: #1\nBREAKING-CHANGE: field removed'
expect patch bump-type $'fix: typo\n\n## Breaking change\nNone'
expect patch bump-type $'chore(deps): bump x\n\nBREAKING CHANGE: in upstream changelog\n\nSigned-off-by: bot'
expect minor bump-type 'feat: add v3.2-RC schemas'
expect minor bump-type 'feat(java): add v3.1 model (#231)'
expect patch bump-type 'fix(ci): drop registry-url (#236)'
expect patch bump-type 'revert: feat: add x'
expect_error bump-type 'delete 3.1-rc3'
expect_error bump-type 'Revert "feat: add x"'
expect_error bump-type 'Feat: capitalized type'
expect_error bump-type 'feat:missing space'
expect_error bump-type 'feature: unknown type'

# bump
expect 5.0.0 bump 4.4.2 major
expect 4.5.0 bump 4.4.2 minor
expect 4.4.3 bump 4.4.2 patch

repo="$(mktemp -d)"
trap 'rm -rf "$repo"' EXIT
cd "$repo" || exit 1
git init -q
git config user.name t
git config user.email t@example.com

commit() {
  local message="$1"; shift
  local f
  for f in "$@"; do mkdir -p "$(dirname "$f")"; echo "$RANDOM" >>"$f"; done
  git add -A
  git commit -q -m "$message"
}

SCHEMA='^v[0-9]+\.[0-9]+(-RC[0-9]*)?/'
GO='^models/golang/'

mkdir -p models/golang
echo 'module github.com/MobilityData/gbfs-json-schema/models/golang/v2' >models/golang/go.mod
commit 'chore: init' v3.1/a.json models/golang/x.go
for tag in v4.4.2 v4.10.0 v4.9.1 v5.0.0-rc1 models/golang/v1.0.2 models/golang/v2.0.0; do git tag "$tag"; done

# latest
expect v4.10.0 latest v
expect models/golang/v2.0.0 latest models/golang/v
expect '' latest models/rust/v

# previous
expect v4.9.1 previous v 4.10.0
expect v4.10.0 previous v 5.0.0
expect v4.4.2 previous v 4.4.3
expect '' previous v 1.0.0
expect models/golang/v1.0.2 previous models/golang/v 2.0.0

# plan: nothing changed since the tags
expect '' plan v "$SCHEMA"
expect '' plan models/golang/v "$GO"

# plan: only matching non-markdown files count
commit 'docs: readme' models/golang/README.md README.md
expect '' plan models/golang/v "$GO"
commit 'fix: schema typo' v3.2-RC/a.json
expect v4.10.1 plan v "$SCHEMA"
expect '' plan models/golang/v "$GO"

# plan: highest bump across commits since the tag, per package
commit 'feat(java)!: breaking java only' models/java/A.java
commit 'feat: new schema field' v3.2-RC/b.json
expect v4.11.0 plan v "$SCHEMA"
commit 'feat(golang): add types' models/golang/y.go
expect models/golang/v2.1.0 plan models/golang/v "$GO"
commit 'refactor!: break both' v3.1/a.json models/golang/x.go
expect v5.0.0 plan v "$SCHEMA"
expect models/golang/v3.0.0 plan models/golang/v "$GO"

# plan: a non-conventional commit touching the package fails, one elsewhere is ignored
git tag v6.0.0
commit 'tweak ci' .github/workflows/x.yml
expect '' plan v "$SCHEMA"
commit 'update schema' v3.1/a.json
expect_error plan v "$SCHEMA"
expect_error plan models/rust/v '^models/rust/'

# check-go
expect '' check-go 2.1.0
expect_error check-go 3.0.0
expect_error check-go 1.5.0
echo 'module github.com/MobilityData/gbfs-json-schema/models/golang' >models/golang/go.mod
expect '' check-go 1.5.0
expect_error check-go 2.0.0

echo
if [[ $failures -gt 0 ]]; then
  echo "$failures failure(s)"
  exit 1
fi
echo "all passed"
