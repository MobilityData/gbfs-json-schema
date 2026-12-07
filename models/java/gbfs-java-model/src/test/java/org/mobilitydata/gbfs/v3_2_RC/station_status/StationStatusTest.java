package org.mobilitydata.gbfs.v3_2_RC.station_status;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;

class StationStatusTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/station_status.json", GBFSStationStatus.class);
    }
}
