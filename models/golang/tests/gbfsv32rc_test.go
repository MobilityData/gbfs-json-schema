package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	gbfs "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/gbfs"
	gbfsversions "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/gbfs_versions"
	geofencingzones "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/geofencing_zones"
	manifest "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/manifest"
	stationinformation "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/station_information"
	stationstatus "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/station_status"
	systemalerts "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/system_alerts"
	systeminformation "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/system_information"
	systempricingplans "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/system_pricing_plans"
	systemregions "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/system_regions"
	vehicleavailability "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/vehicle_availability"
	vehiclestatus "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/vehicle_status"
	vehicletypes "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.2-RC/vehicle_types"

	"github.com/xeipuuv/gojsonschema"
)

const pathToTestFixturesV32RC = "./../../../testFixtures/v3.2-RC/"

func LoadSchemaAndFixtureV32RC(t *testing.T, fileName string) (gojsonschema.JSONLoader, []byte) {

	pathToSchema := "./../../../v3.2-RC/"
	schemaDataBytes, schemaErr := os.ReadFile(pathToSchema + fileName)
	if schemaErr != nil {
		t.Error("Error opening JSON file:", schemaErr)
		return nil, nil
	}
	var schemaData map[string]interface{}
	schemaErr = json.Unmarshal(schemaDataBytes, &schemaData)
	if schemaErr != nil {
		t.Error("Error opening JSON file:", schemaErr)
		return nil, nil
	}
	schemaLoader := gojsonschema.NewGoLoader(schemaData)
	jsonData, err2 := os.ReadFile(pathToTestFixturesV32RC + fileName)
	if err2 != nil {
		t.Error("Error opening JSON file:", err2)
		return nil, nil
	}
	return schemaLoader, jsonData
}

func ValidateSchemaToUnmarshalV32RC(t *testing.T, schemaLoader gojsonschema.JSONLoader, gbfsData interface{}) {
	loader := gojsonschema.NewGoLoader(gbfsData)
	result, err3 := gojsonschema.Validate(schemaLoader, loader)
	if err3 != nil {
		t.Error("Error validating JSON file:", err3)
		return
	}

	if !result.Valid() {
		t.Error("The JSON is NOT valid:")
		for _, desc := range result.Errors() {
			fmt.Printf("- %s\n", desc)
		}
	}
}

func TestGbfsV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "gbfs.json")
	gbfsData, err := gbfs.UnmarshalGbfs(jsonData)
	if err != nil {
		t.Error("Error With Unmarshal:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestGbfsVersionsV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "gbfs_versions.json")
	gbfsData, err := gbfsversions.UnmarshalGbfsVersions(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestGeofencingZonesV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "geofencing_zones.json")
	gbfsData, err := geofencingzones.UnmarshalGeofencingZones(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestManifestV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "manifest.json")
	gbfsData, err := manifest.UnmarshalManifest(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestStationInformationV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "station_information.json")
	gbfsData, err := stationinformation.UnmarshalStationInformation(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestStationStatusV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "station_status.json")
	gbfsData, err := stationstatus.UnmarshalStationStatus(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestSystemAlertsV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "system_alerts.json")
	gbfsData, err := systemalerts.UnmarshalSystemAlerts(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestSystemInformationV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "system_information.json")
	gbfsData, err := systeminformation.UnmarshalSystemInformation(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestSystemPricingPlanV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "system_pricing_plans.json")
	gbfsData, err := systempricingplans.UnmarshalSystemPricingPlans(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestSystemRegionsV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "system_regions.json")
	gbfsData, err := systemregions.UnmarshalSystemRegions(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestVehicleStatusV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "vehicle_status.json")
	gbfsData, err := vehiclestatus.UnmarshalVehicleStatus(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestVehicleTypesV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "vehicle_types.json")
	gbfsData, err := vehicletypes.UnmarshalVehicleTypes(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

func TestVehicleAvailabilityV32RC(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV32RC(t, "vehicle_availability.json")
	gbfsData, err := vehicleavailability.UnmarshalVehicleAvailability(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV32RC(t, schemaLoader, gbfsData)
}

// Fields added in v3.2-RC on top of v3.1 must be in the structs.
// Unmarshal ignores unknown fields, so the fixture tests above cannot catch a missing field.
func TestAddedFieldsV32RC(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		added []string
	}{
		{"vehicle_types.VehicleType", vehicletypes.VehicleType{}, []string{"min_age"}},
		{"station_information.Station", stationinformation.Station{}, []string{"city"}},
		{"system_pricing_plans.Plan", systempricingplans.Plan{}, []string{"fare_capping", "reservation_price_per_min", "reservation_price_flat_rate", "max_rental_duration"}},
		{"manifest.Dataset", manifest.Dataset{}, []string{"area", "country_code"}},
	}
	for _, c := range cases {
		declared := map[string]bool{}
		structType := reflect.TypeOf(c.value)
		for i := 0; i < structType.NumField(); i++ {
			declared[strings.Split(structType.Field(i).Tag.Get("json"), ",")[0]] = true
		}
		for _, field := range c.added {
			if !declared[field] {
				t.Errorf("%s does not declare %q, added in v3.2-RC", c.name, field)
			}
		}
	}
}
