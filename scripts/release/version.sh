#!/usr/bin/env bash
# Release version helpers, driven by Conventional Commits.
#
# Usage:
#   version.sh bump-type <message>             major | minor | patch; exits 1 if the subject is not a Conventional Commit
#   version.sh latest <tag-prefix>             highest X.Y.Z tag named <tag-prefix>X.Y.Z, or nothing
#   version.sh bump <X.Y.Z> <major|minor|patch> the bumped version
#   version.sh plan <tag-prefix> <path-regex> [<commit>]
#                                              next tag for the package, or nothing if no commit since its latest tag
#                                              changed a non-markdown file matching <path-regex>
#   version.sh previous <tag-prefix> <X.Y.Z>  highest existing tag below <tag-prefix>X.Y.Z, or nothing
#   version.sh check-go <X.Y.Z>                exits 1 if models/golang/go.mod's /vN suffix does not fit that version
#
# <message> is a full commit message: the subject (the PR title on a squash merge), then an optional body.
set -euo pipefail

TYPES='feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert'

rank() {
  case "$1" in major) echo 3 ;; minor) echo 2 ;; patch) echo 1 ;; *) echo 0 ;; esac
}

bump_type() {
  local message="$1" subject footer=""
  subject="$(printf '%s\n' "$message" | head -n 1)"
  if ! [[ "$subject" =~ ^($TYPES)(\([^\)]+\))?(!)?:\ .+ ]]; then
    echo "Not a Conventional Commit subject: '$subject'" >&2
    echo "Expected '<type>[(scope)][!]: <description>' with type one of: ${TYPES//|/, }" >&2
    return 1
  fi
  local type="${BASH_REMATCH[1]}" bang="${BASH_REMATCH[3]}"
  # Footers live in the last paragraph of the body, never in the subject.
  if [[ "$(printf '%s\n' "$message" | awk 'NF{n++} END{print n+0}')" -gt 1 ]]; then
    footer="$(printf '%s\n' "$message" | tail -n +2 | awk 'BEGIN{RS=""} {p=$0} END{print p}')"
  fi
  if [[ -n "$bang" ]] || grep -qE '^BREAKING[ -]CHANGE: ' <<<"$footer"; then
    echo major
  elif [[ "$type" == feat ]]; then
    echo minor
  else
    echo patch
  fi
}

version_tags() {
  local prefix="$1"
  git tag -l "${prefix}*" | grep -E "^${prefix//./\\.}[0-9]+\.[0-9]+\.[0-9]+$" | sort -V || true
}

latest_tag() {
  version_tags "$1" | tail -n 1
}

# Highest existing tag below <prefix><version>, for release notes; nothing if there is none.
previous_tag() {
  local prefix="$1" tag="$1$2"
  { version_tags "$prefix"; echo "$tag"; } | sort -uV | grep -B1 -xF "$tag" | grep -vxF "$tag" || true
}

bump_version() {
  local version="$1" bump="$2" major minor patch
  IFS=. read -r major minor patch <<<"$version"
  case "$bump" in
    major) echo "$((major + 1)).0.0" ;;
    minor) echo "${major}.$((minor + 1)).0" ;;
    patch) echo "${major}.${minor}.$((patch + 1))" ;;
    *) echo "Unknown bump '$bump'" >&2; return 1 ;;
  esac
}

# Collected into variables, not piped into `grep -q`, which can fail under pipefail on large inputs.
package_files() {
  local regex="$1" files
  files="$(cat)"
  files="$(grep -E "$regex" <<<"$files" || true)"
  grep -vE '\.md$' <<<"$files" || true
}

plan() {
  local prefix="$1" regex="$2" commit="${3:-HEAD}" latest best="" commit_id bump files
  latest="$(latest_tag "$prefix")"
  if [[ -z "$latest" ]]; then
    echo "No existing tag matches '${prefix}X.Y.Z'; create the first one by hand." >&2
    return 1
  fi
  # Every commit since the latest tag counts, so a release skipped by a cancelled run is picked up by the next one.
  for commit_id in $(git rev-list --reverse "${latest}..${commit}"); do
    files="$(git diff-tree --no-commit-id --name-only -r --root "$commit_id" | package_files "$regex")"
    [[ -z "$files" ]] && continue
    bump="$(bump_type "$(git log -1 --format=%B "$commit_id")")" || {
      echo "Commit $commit_id changes '$regex' but its message is not a Conventional Commit." >&2
      return 1
    }
    if [[ "$(rank "$bump")" -gt "$(rank "$best")" ]]; then best="$bump"; fi
  done
  [[ -z "$best" ]] && return 0
  echo "${prefix}$(bump_version "${latest#"$prefix"}" "$best")"
}

check_go() {
  local version="$1" major module suffix gomod
  gomod="$(git rev-parse --show-toplevel)/models/golang/go.mod"
  major="${version%%.*}"
  module="$(awk '/^module /{print $2}' "$gomod")"
  suffix="$(grep -oE '/v[0-9]+$' <<<"$module" || true)"
  if [[ "$major" -ge 2 && "$suffix" != "/v$major" ]]; then
    echo "Go v$version needs the module path in models/golang/go.mod to end in /v$major (now: $module)." >&2
    return 1
  fi
  if [[ "$major" -lt 2 && -n "$suffix" ]]; then
    echo "Go v$version needs a module path without a /vN suffix (now: $module)." >&2
    return 1
  fi
}

case "${1:-}" in
  bump-type) bump_type "$2" ;;
  latest) latest_tag "$2" ;;
  bump) bump_version "$2" "$3" ;;
  plan) plan "$2" "$3" "${4:-HEAD}" ;;
  previous) previous_tag "$2" "$3" ;;
  check-go) check_go "$2" ;;
  *) sed -n '2,14p' "$0" >&2; exit 2 ;;
esac
