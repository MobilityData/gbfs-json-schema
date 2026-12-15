# Releasing

How to publish schema changes in this repository: a new GBFS version, a new or updated release candidate, or a fix to a released version.

Conventions used below: `X.Y` is the new version, `X.Y-RCn` a release candidate, and `X.W` the previous version. For a release candidate, use `X.Y-RCn` wherever `X.Y` appears (folder names, `version` const, `$id`).

The spec lives in [MobilityData/gbfs](https://github.com/MobilityData/gbfs). Each GBFS version is a tag there (for example `v3.0`, `v3.1`).

## New GBFS version or release candidate

Each step below is a separate PR, merged to `master` on its own and leaving `master` green.

### 1. Schemas and fixtures

Schema folder:

- Copy the previous version's folder: `cp -r vX.W vX.Y`.
- In every file, update `$id` to `https://github.com/MobilityData/gbfs-json-schema/blob/master/vX.Y/<file>.json` (for example `.../vX.Y/station_information.json`). Do not use a `#` fragment: JSON Schema 2019-09 and later forbid it in `$id`, and some validators reject it.
- In every file except `manifest.json`, update the `version` const to `"X.Y"`. `manifest.json` accepts any version with a pattern, since one manifest is shared by all versions of a system.
- Version lists (`gbfs_versions.json` and `manifest.json` `versions[].version`) use a pattern, not an enum, so no folder needs a new version added.
- Apply the spec changes between the two GBFS tags: `https://github.com/MobilityData/gbfs/compare/vX.W...vX.Y`. Add or remove files if the spec adds or removes feeds.
- For a final release, also compare against the last release candidate (`vX.Y-RCn...vX.Y`). The final can drop or rename fields that were in the RC.

Fixtures:

- Add `testFixtures/vX.Y/` with one valid example per schema file (start from the previous version's fixtures).
- Check that every fixture validates against its schema. `validate_json.yml` only checks that the schemas themselves are valid. The Go binding tests validate fixtures against the root schemas once a test exists for the version.

Keep the previous release candidate folder and its fixtures: some bindings still read them until step 3.

### 2. Bindings

One PR per binding, in any order, each following the steps in the binding's README.

Bindings that read the root schema or fixture folders. Update them after step 1, and before step 3:

- [Java](models/java/README.md#adding-or-updating-a-gbfs-version)
- [TypeScript](models/typescript/README.md#adding-or-updating-a-gbfs-version)
- [Go](models/golang/README.md#adding-or-updating-a-gbfs-version)

Bindings maintained by hand, independent of the root folders. They can be updated at any time and are not required for a release:

- [Rust](models/rust/README.md#adding-or-updating-a-gbfs-version)
- [OpenAPI](models/openapi/README.md#adding-or-updating-a-gbfs-version)

### 3. Remove the previous release candidate

Applies when a final version replaces its release candidate, or a new release candidate replaces the previous one. Open it only after the Java, TypeScript and Go PRs are merged.

- Check that no binding still reads the old RC schema or fixture folders: search for `X.Y-RCn`, `X_Y_RCn` and `X.Y_RCn` under `models/` and `scripts/`.
- Delete `vX.Y-RCn/`, `testFixtures/vX.Y-RCn/` and every binding test that reads them.

Removing a root schema or fixture folder breaks any binding that still reads it, and the binding PR checks only run when `models/<lang>/**` changes, so a PR that only deletes schema folders does not catch it.

## Fix to an existing version or release candidate

Applies to corrections inside an existing `vX.Y/` or `vX.Y-RCn/` folder.

- Fix the schema, and the matching fixture in `testFixtures/` if needed, in one PR.
- The bindings do not pick up the fix on their own. Follow up with one PR per binding that should ship it, following the binding's README. Java and TypeScript regenerate from the root folders but are only published when `models/<lang>/**` changes, so they need at least a version bump.

## Releases and publishing

PRs are squash-merged: the PR title becomes the commit subject, and the commit message is blank unless you add one when merging. Keep the default squash title.

The PR title must be a [Conventional Commit](https://www.conventionalcommits.org/) (`pr_title_check.yml`), and it sets the version bump:

- `type!:`: major. A `BREAKING CHANGE:` footer added to the commit message when merging also counts, but the PR check only sees the title, so prefer `!`.
- `feat:`: minor.
- Anything else: patch.

GitHub's Revert button titles PRs `Revert "..."`; rename them to `revert: ...`.

| Package | Released when merged changes touch (markdown excluded) | Version | Tag |
|---|---|---|---|
| Schemas | a root `vX.Y/` or `vX.Y-RCn/` folder | bump of the latest schema tag | `vX.Y.Z` |
| Go module | `models/golang/` | bump of the latest Go tag | `models/golang/vX.Y.Z` |
| Java (Maven Central) | `models/java/` | `gbfs-java-model/pom.xml` | `models/java/vX.Y.Z` |
| TypeScript (npm) | `models/typescript/` | `package.json` | `models/typescript/vX.Y.Z` |
| Rust (crates.io) | `models/rust/` | `Cargo.toml` | `models/rust/vX.Y.Z` |

- `release.yml` releases the schemas and the Go module. It looks at every commit since the package's latest tag and applies the highest bump among the commits that changed it.
- A Go major release (v2 and up) needs the module path in `go.mod`, and every import, to end in the matching `/vN`. Any breaking PR that changes `models/golang/` is a Go major release, whatever its scope; the PR check fails if `go.mod` does not match.
- The Java, TypeScript and Rust publish workflows tag in a separate job after publishing (`tag_binding.yml`). If only that job fails, re-run it alone; re-running the publish job fails because the version is already published. Their PR checks fail unless the package version is bumped.
- To release a different version, such as a backport, run `release.yml` manually on `master` with the package and an exact version. Only the highest schema version is marked Latest.
