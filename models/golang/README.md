# Golang GBFS Language Bindings

Golang types for parsing and working with General Bikeshare Feed Specification (GBFS) data, ensuring type safety and code consistency in Golang projects.

## Add the Dependency

To use the `gbfs-language-bindings` structs in your own project, you need to
first install this library with: 

```
go get github.com/MobilityData/gbfs-json-schema/models/golang/v3
```

## Versions
Currently versions 3.0, 3.1 and 3.2-RC of GBFS are supported

Upgrading from v2? The module path is now `github.com/MobilityData/gbfs-json-schema/models/golang/v3`, so imports change from `models/golang/v2/v3.x/...` to `models/golang/v3/v3.x/...`. In the `manifest` and `gbfs_versions` packages, versions are `string` instead of a list of known versions: `VersionVersion`, `ManifestVersion` and their constants (`The23`, `Purple30`, `Fluffy30`, ...) are removed, `GbfsVersionsVersion` is renamed `VersionEnum`, and `manifest` `VersionElement` is renamed `Version`.

Upgrading from v1? The module path is now `github.com/MobilityData/gbfs-json-schema/models/golang/v2`, so imports change from `models/golang/v3.x/...` to `models/golang/v2/v3.x/...`.

Moving from v3.1-RC3 to v3.1? The `models/golang/v3.1-RC3/...` packages are removed in v2. Import `models/golang/v2/v3.1/...` instead. Fields that were in v3.1-RC3 but not in the final v3.1 are removed: `min_age`, `city`, `fare_capping`, `reservation_price_per_min`, `reservation_price_flat_rate`, and the manifest `area` and `country_code`. In `vehicle_availability`, `vehicle_equipment` is now `[]VehicleEquipment` instead of `[]string`.

## Example Code
Using the pre-build unmarshaller
```go
import(
    "net/http"
    "io"
    v30systemInformation "github.com/MobilityData/gbfs-json-schema/models/golang/v3/v3.0/system_information"
)
const url = "https://berlin.example.tier-services.io/tier_paris/gbfs/3.0/system-information";
resp, err := http.Get(url)
defer resp.Body.Close()
body, err := io.ReadAll(resp.Body)
systemInformationData, unmarshalError := v30systemInformation.UnmarshalSystemInformation(body)
if unmarshalError != nil {
    // NOTE: If any type mismatch occurs (ex: number instead of string) it will show up as an error
    fmt.Println("Error unmarshelling:", err)
}
// systemInformationData is now typed as SystemInformation
```
Or you can do it manually
```go
import(
    "net/http"
    "encoding/json"
    "io"
    v30systemInformation "github.com/MobilityData/gbfs-json-schema/models/golang/v3/v3.0/system_information"
)
const url = "https://berlin.example.tier-services.io/tier_paris/gbfs/3.0/system-information";
resp, errHttp := http.Get(url)
defer resp.Body.Close()
body, errRead := io.ReadAll(resp.Body)

var systemInformationData v30systemInformation.SystemInformation
errMarshel := json.Unmarshal(body, &systemInformationData)
if errMarshel != nil {
    // NOTE: If any type mismatch occurs (ex: number instead of string) it will show up as an error
    fmt.Println("Error unmarshaling JSON:", err)
}

// systemInformationData is now typed as SystemInformation
```

## Important to Note
When unmarshalling data Golang sets defaults if the required value does not exist
```
int, int8, int16, int32, int64: 0
uint, uint8 (byte), uint16, uint32, uint64: 0
float32, float64: 0.0
string: "" (empty string)
bool: false
Pointers, slices, maps, channels, functions, and interfaces: nil
```

## Adding or updating a GBFS version

The generated models are committed. The tests read the root schema folders (`../../vX.Y/`) and fixtures (`../../testFixtures/vX.Y/`). See [RELEASING.md](../../RELEASING.md) for the full release process.

To add a version (`X.Y` or `X.Y-RCn`), or to pick up a schema fix:

- From the repository root, run `./scripts/generate_go_models.sh X.Y` to (re)generate `models/golang/vX.Y/`.
- For a new version, add a test in `tests` and add the version to the Versions section above.

To remove a version, delete `vX.Y/` and its test.

Merging a change to `models/golang/` tags a new module version, bumped from the PR title (see [RELEASING.md](../../RELEASING.md#releases-and-publishing)). Any breaking PR (`!` in the title) that changes this folder must also move the module path in `go.mod` and every import to the next `/vN` suffix.
