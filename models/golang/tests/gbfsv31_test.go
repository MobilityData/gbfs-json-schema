package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	gbfs "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/gbfs"
	gbfsversions "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/gbfs_versions"
	geofencingzones "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/geofencing_zones"
	manifest "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/manifest"
	stationinformation "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/station_information"
	stationstatus "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/station_status"
	systemalerts "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/system_alerts"
	systeminformation "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/system_information"
	systempricingplans "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/system_pricing_plans"
	systemregions "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/system_regions"
	vehicleavailability "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/vehicle_availability"
	vehiclestatus "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/vehicle_status"
	vehicletypes "github.com/MobilityData/gbfs-json-schema/models/golang/v2/v3.1/vehicle_types"

	"github.com/xeipuuv/gojsonschema"
)

const pathToTestFixturesV31 = "./../../../testFixtures/v3.1/"

func LoadSchemaAndFixtureV31(t *testing.T, fileName string) (gojsonschema.JSONLoader, []byte) {

	pathToSchema := "./../../../v3.1/"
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
	jsonData, err2 := os.ReadFile(pathToTestFixturesV31 + fileName)
	if err2 != nil {
		t.Error("Error opening JSON file:", err2)
		return nil, nil
	}
	return schemaLoader, jsonData
}

func ValidateSchemaToUnmarshalV31(t *testing.T, schemaLoader gojsonschema.JSONLoader, gbfsData interface{}) {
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

func TestGbfsV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "gbfs.json")
	gbfsData, err := gbfs.UnmarshalGbfs(jsonData)
	if err != nil {
		t.Error("Error With Unmarshal:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestGbfsVersionsV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "gbfs_versions.json")
	gbfsData, err := gbfsversions.UnmarshalGbfsVersions(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestGeofencingZonesV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "geofencing_zones.json")
	gbfsData, err := geofencingzones.UnmarshalGeofencingZones(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestManifestV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "manifest.json")
	gbfsData, err := manifest.UnmarshalManifest(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestStationInformationV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "station_information.json")
	gbfsData, err := stationinformation.UnmarshalStationInformation(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestStationStatusV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "station_status.json")
	gbfsData, err := stationstatus.UnmarshalStationStatus(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestSystemAlertsV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "system_alerts.json")
	gbfsData, err := systemalerts.UnmarshalSystemAlerts(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestSystemInformationV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "system_information.json")
	gbfsData, err := systeminformation.UnmarshalSystemInformation(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestSystemPricingPlanV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "system_pricing_plans.json")
	gbfsData, err := systempricingplans.UnmarshalSystemPricingPlans(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestSystemRegionsV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "system_regions.json")
	gbfsData, err := systemregions.UnmarshalSystemRegions(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestVehicleStatusV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "vehicle_status.json")
	gbfsData, err := vehiclestatus.UnmarshalVehicleStatus(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestVehicleTypesV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "vehicle_types.json")
	gbfsData, err := vehicletypes.UnmarshalVehicleTypes(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

func TestVehicleAvailabilityV31(t *testing.T) {
	schemaLoader, jsonData := LoadSchemaAndFixtureV31(t, "vehicle_availability.json")
	gbfsData, err := vehicleavailability.UnmarshalVehicleAvailability(jsonData)
	if err != nil {
		t.Error("Error UnmarshalGbfs:", err)
		return
	}
	ValidateSchemaToUnmarshalV31(t, schemaLoader, gbfsData)
}

// Fields that were in v3.1-RC3 and removed in the final v3.1 must not be in the structs.
// Unmarshal ignores unknown fields, so the fixture tests above cannot catch a leftover field.
func TestRemovedFieldsSinceV31RC3(t *testing.T) {
	cases := []struct {
		name    string
		value   interface{}
		removed []string
	}{
		{"vehicle_types.VehicleType", vehicletypes.VehicleType{}, []string{"min_age"}},
		{"station_information.Station", stationinformation.Station{}, []string{"city"}},
		{"system_pricing_plans.Plan", systempricingplans.Plan{}, []string{"fare_capping", "reservation_price_per_min", "reservation_price_flat_rate"}},
		{"manifest.Dataset", manifest.Dataset{}, []string{"area", "country_code"}},
	}
	for _, c := range cases {
		declared := map[string]bool{}
		structType := reflect.TypeOf(c.value)
		for i := 0; i < structType.NumField(); i++ {
			declared[strings.Split(structType.Field(i).Tag.Get("json"), ",")[0]] = true
		}
		for _, field := range c.removed {
			if declared[field] {
				t.Errorf("%s still declares %q, removed in v3.1", c.name, field)
			}
		}
	}
}
