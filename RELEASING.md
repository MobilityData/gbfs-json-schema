# Releasing

How to publish schema changes in this repository: a new GBFS version, a new or updated release candidate, or a fix to a released version.

Conventions used below: `X.Y` is the new version, `X.Y-RCn` a release candidate, and `X.W` the previous version. For a release candidate, use `X.Y-RCn` wherever `X.Y` appears (folder names, `version` const), except in `$id` (see below).

The spec lives in [MobilityData/gbfs](https://github.com/MobilityData/gbfs). Each GBFS version is a tag there (for example `v3.0`, `v3.1-RC3`).

## New GBFS version or release candidate

Each step below is a separate PR, merged to `master` on its own and leaving `master` green.

### 1. Schemas and fixtures

Schema folder:

- Copy the previous version's folder: `cp -r vX.W vX.Y`.
- In every file, update `$id`:
  - Final version: `https://github.com/MobilityData/gbfs/blob/vX.Y/gbfs.md#<file>json` (for example `#station_informationjson`).
  - Release candidate: `https://github.com/MobilityData/gbfs-json-schema/blob/master/vX.Y-RCn/<file>.json`.
- In every file, update the `version` const to `"X.Y"`.
- In `vX.Y/gbfs_versions.json` and `vX.Y/manifest.json`, add `"X.Y"` to the `version` enum.
- Apply the spec changes between the two GBFS tags: `https://github.com/MobilityData/gbfs/compare/vX.W...vX.Y`. Add or remove files if the spec adds or removes feeds.
- For a final release, also compare against the last release candidate (`vX.Y-RCn...vX.Y`). The final can drop or rename fields that were in the RC.

Older versions:

- For a final release, add `"X.Y"` to the `version` enum in every older `gbfs_versions.json` and, for 3.x versions, `manifest.json`.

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
- Remove the old RC from `version` enums in other folders if it was added there.

Removing a root schema or fixture folder breaks any binding that still reads it, and the binding PR checks only run when `models/<lang>/**` changes, so a PR that only deletes schema folders does not catch it.

## Fix to an existing version or release candidate

Applies to corrections inside an existing `vX.Y/` or `vX.Y-RCn/` folder.

- Fix the schema, and the matching fixture in `testFixtures/` if needed, in one PR.
- The bindings do not pick up the fix on their own. Follow up with one PR per binding that should ship it, following the binding's README. Java and TypeScript regenerate from the root folders but are only published when `models/<lang>/**` changes, so they need at least a version bump.

## Releases and publishing

- On every push to `master` that changes a file under a root `vX.Y/` folder, `auto_release_on_json_schema_change.yml` creates a GitHub release with the next patch version (regex `^v[0-9]+\.[0-9]+/`). Changes to release candidate folders (`vX.Y-RCn/`) do not match and do not create a release; create one manually if needed.
- Breaking changes, such as removing a schema folder, need a major release created manually.
- Merges to `master` that change a binding publish it automatically: `models/java/**` to Maven Central, `models/typescript/**` to npm, `models/rust/**` to crates.io. The PR checks for these three fail unless the package version is bumped.
