#!/usr/bin/env bash
# Creates the GitHub release and tag models/<binding>/v<version> for a binding, reading the version from its
# package file. Skips if the tag exists, so it is safe to re-run.
#
# Usage: tag-binding.sh <java|typescript|rust> [--dry-run]
# Needs GH_TOKEN with contents: write, and GITHUB_SHA (set by GitHub Actions).
set -euo pipefail

binding="$1"
root="$(git rev-parse --show-toplevel)"

case "$binding" in
  java)
    name=Java
    version="$(python3 -c 'import sys, xml.etree.ElementTree as E
ns = {"m": "http://maven.apache.org/POM/4.0.0"}
print(E.parse(sys.argv[1]).getroot().find("m:version", ns).text)' "$root/models/java/gbfs-java-model/pom.xml")"
    ;;
  typescript)
    name=TypeScript
    version="$(jq -r .version "$root/models/typescript/package.json")"
    ;;
  rust)
    name=Rust
    version="$(sed -n '/^\[package\]/,/^\[/p' "$root/models/rust/Cargo.toml" | sed -nE 's/^version = "([^"]+)".*/\1/p' | head -n 1)"
    ;;
  *)
    echo "Unknown binding '$binding'" >&2
    exit 2
    ;;
esac

if ! [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Could not read an X.Y.Z version for $binding (got '$version')" >&2
  exit 1
fi

prefix="models/${binding}/v"
tag="${prefix}${version}"

if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
  echo "Tag $tag already exists; nothing to do."
  exit 0
fi

previous="$("$root/scripts/release/version.sh" previous "$prefix" "$version")"
args=(--target "${GITHUB_SHA:?}" --title "${name} binding v${version}" --generate-notes --latest=false)
if [[ -n "$previous" ]]; then
  args+=(--notes-start-tag "$previous")
fi

if [[ "${2:-}" == --dry-run ]]; then
  echo "gh release create $tag ${args[*]}"
else
  gh release create "$tag" "${args[@]}"
fi
