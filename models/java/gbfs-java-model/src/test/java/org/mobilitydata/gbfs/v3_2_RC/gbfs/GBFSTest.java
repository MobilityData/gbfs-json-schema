package org.mobilitydata.gbfs.v3_2_RC.gbfs;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;

class GBFSTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/gbfs.json", GBFSGbfs.class);
    }
}
