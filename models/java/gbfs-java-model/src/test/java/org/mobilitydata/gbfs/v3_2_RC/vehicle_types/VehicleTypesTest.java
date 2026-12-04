package org.mobilitydata.gbfs.v3_2_RC.vehicle_types;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;

class VehicleTypesTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/vehicle_types.json", GBFSVehicleTypes.class);
    }
}
