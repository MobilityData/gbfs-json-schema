package org.mobilitydata.gbfs.v3_1.gbfs;

import org.mobilitydata.gbfs.TestBase;
import org.junit.jupiter.api.Test;

class GBFSTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_1/gbfs.json", GBFSGbfs.class);
    }
}
