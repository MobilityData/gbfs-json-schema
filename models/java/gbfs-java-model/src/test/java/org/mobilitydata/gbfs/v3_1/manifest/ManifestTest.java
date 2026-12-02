package org.mobilitydata.gbfs.v3_1.manifest;

import org.mobilitydata.gbfs.TestBase;

import org.junit.jupiter.api.Test;

class ManifestTest extends TestBase {
    @Test
    void testUnmarshal() {
        assertUnmarshalDoesNotThrow("v3_1/manifest.json", GBFSManifest.class);
    }
}
