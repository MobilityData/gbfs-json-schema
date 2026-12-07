package org.mobilitydata.gbfs.v3_2_RC.gbfs_versions;

import org.mobilitydata.gbfs.TestBase;

import org.junit.jupiter.api.Test;

class GBFSVersionsTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/gbfs_versions.json", GBFSGbfsVersions.class);
    }
}
