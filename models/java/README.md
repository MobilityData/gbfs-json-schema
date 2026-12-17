# gbfs-java-model

![Maven Central Version](https://img.shields.io/maven-central/v/org.mobilitydata/gbfs-java-model.svg)

Generates Java model from GBFS json schema using jsonschema2pojo with Jackson 3 annotations.

The model depends on [Jackson 3](https://github.com/FasterXML/jackson) (`tools.jackson` databind) and
the Jackson 3 version of [geojson-jackson](https://github.com/opendatalab-de/geojson-jackson).
The generated classes still use the `com.fasterxml.jackson.annotation` annotations, which are shared
by Jackson 2 and 3. From version 2.0.0 the model can no longer be used with a Jackson 2 `ObjectMapper`: the geofencing
geometry types carry Jackson 3 (de)serializers, and the v3.x date handling (see below) relies on Jackson 3
annotations that Jackson 2 silently ignores.

Upgrading from 1.x? See the [migration guide](MIGRATING_TO_2.md).

Upgrading from 2.x? The `org.mobilitydata.gbfs.v3_1_RC3.*` packages are replaced by `org.mobilitydata.gbfs.v3_1.*` (GBFS v3.1).
Fields that were in v3.1-RC3 but not in the final v3.1 are removed: `min_age`, `city`, `fare_capping`,
`reservation_price_per_min`, `reservation_price_flat_rate`, and the manifest `area` and `country_code`.
In `vehicle_availability`, `vehicle_equipment` is now a `List<VehicleEquipment>` enum instead of `List<String>`, so an
unknown value fails to parse unless `tools.jackson.databind.cfg.EnumFeature.READ_UNKNOWN_ENUM_VALUES_AS_NULL` is
enabled, in which case it becomes a `null` entry in the list. The `vehicle_availability` classes (`GBFSVehicleAvailability`,
`GBFSData`, `GBFSVehicle`, `GBFSAvailability`) also keep unknown fields in `additionalProperties` instead of silently
dropping them (or failing, if `FAIL_ON_UNKNOWN_PROPERTIES` is enabled).

GBFS v3.2-RC is available in the `org.mobilitydata.gbfs.v3_2_RC.*` packages (from 3.1.0), next to v3.1. The manifest
`area` is an `org.geojson.MultiPolygon`, like `station_area` and the geofencing zone geometries.

From 4.0.0, `GBFSVersion.getVersion()` in `gbfs_versions` (v2.2 and later) and `manifest` returns a `String` instead of an
enum, so feeds that list a version newer than the model still parse.

In order to avoid naming conflicts in generated classes, each feed gets its own package, and all
classes are prefixed with "GBFS".

Packages include GBFS versions to accommodate for future releases which may include older versions,
since some consumers may need to handle multiple non-compatible versions in the same application 
(i.e. you should be able to parse v2.1 feeds with the v2.2 package, but v3.0 package would not
be able to parse v2.2 feeds).

## Java module

The jar is a Java module named `org.mobilitydata.gbfs`. It requires `tools.jackson.databind` and `geojson.jackson`
(both transitively, since `org.geojson.MultiPolygon` is part of the public API) and exports the model packages.
Jackson reads and writes the classes through their public getters and setters, so no package is opened.
`geojson-jackson` has no module descriptor, so `geojson.jackson` is a filename-derived automatic module and the
compiler warns about it when building this project.
On the classpath nothing changes. If you used the jar on the module path before 2.1.0, the automatic module was
named `gbfs.java.model`, so update `requires gbfs.java.model;` to `requires org.mobilitydata.gbfs;`. Reflection into
the model packages by libraries other than Jackson (for example Gson) now needs `--add-opens`. The
`org.mobilitydata.gbfs.jackson` serializers are exported to Jackson only, whereas the automatic module exported them
to everyone.

When adding a GBFS version or feed, add its packages to `gbfs-java-model/src/main/java/module-info.java`.
`ModuleDescriptorTest` fails if one is missing.

## Add the Dependency 

To use the `gbfs-java-model` classes in your own project, you need to add
an appropriate dependency.  We publish our module to the [Maven Central Repository](http://search.maven.org/)
so that it can be easily referenced by Java build tools like Maven, Ivy, and Gradle.

For [Maven](http://maven.apache.org/), add the following to your `pom.xml`
dependencies section:

```xml
<dependency>
  <groupId>org.mobilitydata</groupId>
  <artifactId>gbfs-java-model</artifactId>
  <version>4.0.0</version>
</dependency>
```

For [Gradle](https://www.gradle.org/), add the following to your `build.gradle`
dependecies section:

```
implementation group: 'org.mobilitydata', name: 'gbfs-java-model', version: '4.0.0'
```

Make sure the Maven central repository is referenced by your project.

## Example Code
```java
import org.mobilitydata.gbfs.v3_0.vehicle_status.GBFSVehicleStatus;
import tools.jackson.databind.ObjectMapper;

// Assume you use Jackson's ObjectMapper for serializing / deserializing,
// this is just one of many options
ObjectMapper objectMapper = new ObjectMapper();

// Assume some InputStream containing a serialized instance of vehicle_status.json
// Deserialize into corresponding java class
GBFSVehicleStatus vehicleStatus = objectMapper.readValue(inputStream, GBFSVehicleStatus.class);

// It can be serialized in a similar fashion,
objectMapper.writeValue(outputStream, vehicleStatus);
```

### Dates

Timestamps follow the GBFS spec for each version. In v2.x they are integers (POSIX time). In v3.x
(v3.0, v3.1 and v3.2-RC) they are RFC 3339 date-time strings, which are mapped to `java.util.Date`. These are written as UTC
(e.g. `2023-07-17T13:34:13Z`), independent of the `ObjectMapper` configuration, and any RFC 3339
date-time (with `Z` or a numeric offset) is accepted when reading. Other values, including epoch
numbers, are rejected.

### Special cases: in v2.x

Note: This does not apply to v3.0

#### gbfs.json

There is no support in jsonschema2pojo to handle "patternProperties" sanely, it will just result
in a class without any properties. The `gbfs.json` feed uses "patternProperties" for the `data`
property to define an object per language, where the language code is the name of the property.

The generated Gbfs class is therefore extended by 
[gbfs-java-model/src/main/java/org/mobilitydata/gbfs/v2_2/gbfs/GBFS.java](gbfs-java-model/src/main/java/org/mobilitydata/gbfs/v2_2/gbfs/GBFS.java) 
to override the `data` property with a Map implementation. This extended class should be used
when unmarshalling the `gbfs.json` feed.

#### station_information.json

In v2.x the properties `vehicle_capacity` and `vehicle_type_capacity` in `station_information`, are objects
whose keys are vehicle type ids. The generated classes for these properties are `GBFSVehicleCapacity` and
`GBFSVehicleTypeCapacity` respectively. To mapped key-value pairs can be accessed via the property `additionalProperties`
of these generated classes.

## Adding or updating a GBFS version

The model is generated from the root schema folders (`../../vX.Y/`) at build time. See [RELEASING.md](../../RELEASING.md) for the full release process.

To add a version (`X.Y` or `X.Y-RCn`), in `gbfs-java-model`:

- `bin/schema-to-subfolders.sh`: add the version to `versions`.
- `pom.xml`: add a `generate-vX.Y-sources` execution (`sourceDirectory` `resources/vX.Y`, `targetPackage` `org.mobilitydata.gbfs.vX_Y`).
- `src/main/java/module-info.java`: export every new `org.mobilitydata.gbfs.vX_Y.<file>` package (`ModuleDescriptorTest` fails otherwise).
- Add tests and test resources under `src/test`. The tests use their own copies in `src/test/resources`, not `testFixtures/`.

To remove a version, revert the steps above.

For any change, including a schema fix that only touches the root folders, bump `version` in `gbfs-java-model/pom.xml`. Merging to `master` publishes to Maven Central.

## Maven central
This project is available in the central maven repository.
See https://search.maven.org/search?q=g:org.mobilitydata

## Contributions
We extend our gratitude to [Entur](https://www.entur.org/) for generously providing us with this repository. Their support and contribution have been instrumental in advancing our project and fostering collaboration within the community. Thank you, Entur, for your dedication to open source and for empowering developers worldwide.
