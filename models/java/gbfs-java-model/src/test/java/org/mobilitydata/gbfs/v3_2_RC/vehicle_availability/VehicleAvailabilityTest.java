package org.mobilitydata.gbfs.v3_2_RC.vehicle_availability;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.cfg.EnumFeature;
import tools.jackson.databind.json.JsonMapper;

import java.util.Arrays;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

class VehicleAvailabilityTest extends TestBase {
	private static final String FEED_WITH_EQUIPMENT = """
			{"last_updated": "2024-01-01T00:00:00Z", "ttl": 0, "version": "3.2-RC",
			 "data": {"vehicles": [{"vehicle_id": "v1", "vehicle_type_id": "t1", "station_id": "s1",
			   "vehicle_equipment": ["child_seat_a", %s],
			   "availabilities": [{"from": "2024-01-01T00:00:00Z"}]}]}}
			""";

	@Test
	void testUnmarshal() {
		assertUnmarshalDoesNotThrow("v3_2_RC/vehicle_availability.json", GBFSVehicleAvailability.class);
	}

	@Test
	void vehicleEquipmentIsAnEnum() {
		GBFSVehicle vehicle = vehicle(new ObjectMapper(), "\"snow_chains\"");
		assertThat(vehicle.getVehicleEquipment()).containsExactly(VehicleEquipment.CHILD_SEAT_A, VehicleEquipment.SNOW_CHAINS);
	}

	@Test
	void unknownVehicleEquipmentFailsByDefault() {
		assertThatThrownBy(() -> vehicle(new ObjectMapper(), "\"helmet\"")).isInstanceOf(JacksonException.class);
	}

	@Test
	void unknownVehicleEquipmentIsNullWithReadUnknownEnumValuesAsNull() {
		ObjectMapper mapper = JsonMapper.builder().enable(EnumFeature.READ_UNKNOWN_ENUM_VALUES_AS_NULL).build();
		assertThat(vehicle(mapper, "\"helmet\"").getVehicleEquipment()).containsExactly(VehicleEquipment.CHILD_SEAT_A, null);
	}

	@Test
	void unknownFieldsAreKept() {
		String json = FEED_WITH_EQUIPMENT.formatted("\"snow_chains\"").replace("\"vehicle_id\": \"v1\"", "\"vehicle_id\": \"v1\", \"foo\": 1");
		GBFSVehicle vehicle = new ObjectMapper().readValue(json, GBFSVehicleAvailability.class).getData().getVehicles().get(0);
		assertThat(vehicle.getAdditionalProperties()).containsEntry("foo", 1);
	}

	@Test
	void vehicleEquipmentValuesMatchTheSpec() {
		assertThat(Arrays.stream(VehicleEquipment.values()).map(VehicleEquipment::value))
				.containsExactlyInAnyOrder("child_seat_a", "child_seat_b", "child_seat_c", "winter_tires", "snow_chains");
	}

	private static GBFSVehicle vehicle(ObjectMapper mapper, String secondEquipment) {
		return mapper.readValue(FEED_WITH_EQUIPMENT.formatted(secondEquipment), GBFSVehicleAvailability.class)
				.getData().getVehicles().get(0);
	}
}
