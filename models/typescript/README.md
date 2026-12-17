# Typescript GBFS Language Bindings

[![npm version](https://badge.fury.io/js/gbfs-typescript-types.svg)](http://badge.fury.io/js/gbfs-typescript-types)

TypeScript types for parsing and working with General Bikeshare Feed Specification (GBFS) data, ensuring type safety and code consistency in TypeScript projects

## Add the Dependency

To use `gbfs-typescript-types` in your own project, you need to
first install our [Node.js npm package](https://www.npmjs.com/package/gbfs-typescript-types):

```
npm install gbfs-typescript-types --save-dev
```

## Versions
- v2.3
- v3.0
- v3.1
- v3.2-RC (import from `gbfs-typescript-types/v3.2-RC`, root alias `v32rc`)

The types do not enforce schema rules such as `reservation_price_per_min` and `reservation_price_flat_rate` being mutually exclusive; validate against the JSON schema for that.

Upgrading from 2.x? Versions in `gbfs_versions` and `manifest` are now `string`, so feeds that list a version newer than the types still type-check:
- `manifest` `version` and the `version` of each `versions[]` entry in `gbfs_versions` and `manifest` are `string` instead of a union of known versions.
- The `VersionVersion` and `ManifestVersion` types are removed; `gbfs_versions` `GbfsVersionsVersion` is renamed `VersionEnum`, and `manifest` `VersionElement` is renamed `Version`.

Upgrading from 1.x? The `v3.1-RC3` types are replaced by `v3.1`:
- Import from `gbfs-typescript-types/v3.1` instead of `gbfs-typescript-types/v3.1-RC3`, and use the root alias `v31` instead of `v31rc`.
- Fields that were in v3.1-RC3 but not in the final v3.1 are removed: `min_age`, `city`, `fare_capping`, `reservation_price_per_min`, `reservation_price_flat_rate`, and the manifest `area` and `country_code`.
- `vehicle_availability` `vehicle_equipment` is now a union of the GBFS values (`child_seat_a`, `child_seat_b`, `child_seat_c`, `winter_tires`, `snow_chains`) instead of `string`.

## Example Code
```typescript
// top level import
import { v3 } from 'gbfs-typescript-types';

// high level types
import { SystemInformation } from 'gbfs-typescript-types/v3.0';

// lower level properties need to have path specified
import { Data as SystemInformationData } from 'gbfs-typescript-types/v3.0/system_information';
import { Data as VehicleStatusData } from 'gbfs-typescript-types/v3.0/vehicle_status';

let vehicleStatus: v3.VehicleStatus;
let systemInformationData: SystemInformationData;
const url = "https://berlin.example.tier-services.io/tier_paris/gbfs/3.0/system-information";
fetch(url).then((systemInformationResponse) => {
    systemInformationResponse.json().then((systemInformationJson: SystemInformation) => {
        systemInformationJson // will have access to types
        systemInformationData = systemInformationJson.data;
    })
})
```

## Adding or updating a GBFS version

The types are generated from the root schema folders (`../../vX.Y/`) by `scripts/generate_typescript_models.sh`, run by `prepare`. See [RELEASING.md](../../RELEASING.md) for the full release process.

To add a version (`X.Y` or `X.Y-RCn`):

- `scripts/generate_typescript_models.sh`: add the version to `gbfs_versions`.
- `package.json`: add `vX.Y` to `files`.
- `.gitignore`: add `vX.Y/*` and `!vX.Y/index.d.ts`.
- `.npmignore`: add `!vX.Y/*` and `!vX.Y/index.d.ts`.
- Add `vX.Y/index.d.ts` (re-exports the generated files) and export it from the root `index.d.ts`.
- Add `tests/vX.Y.spec.ts` (reads `testFixtures/vX.Y/`).
- Add the version to the Versions section above.

To remove a version, revert the steps above.

For any change, including a schema fix that only touches the root folders, bump `version` in `package.json`. Merging to `master` publishes to npm.
