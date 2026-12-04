package org.mobilitydata.gbfs.v3_2_RC.vehicle_status;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;

class VehicleStatusTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/vehicle_status.json", GBFSVehicleStatus.class);
    }
}
