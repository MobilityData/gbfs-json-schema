package org.mobilitydata.gbfs.v3_2_RC.system_information;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;

class SystemInformationTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/system_information.json", GBFSSystemInformation.class);
    }
}
