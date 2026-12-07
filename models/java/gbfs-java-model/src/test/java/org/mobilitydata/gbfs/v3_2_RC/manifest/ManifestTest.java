package org.mobilitydata.gbfs.v3_2_RC.manifest;

import org.mobilitydata.gbfs.TestBase;

import org.junit.jupiter.api.Test;

class ManifestTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_2_RC/manifest.json", GBFSManifest.class);
    }
}
