package org.mobilitydata.gbfs.v3_2_RC.system_regions;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;

class SystemRegionsTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/system_regions.json", GBFSSystemRegions.class);
    }
}
