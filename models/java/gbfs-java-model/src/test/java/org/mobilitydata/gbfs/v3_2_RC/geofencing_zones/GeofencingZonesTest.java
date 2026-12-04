package org.mobilitydata.gbfs.v3_2_RC.geofencing_zones;

import org.mobilitydata.gbfs.TestBase;

import org.geojson.LngLatAlt;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class GeofencingZonesTest extends TestBase {
    @Test
    void testUnmarshal() {
        GBFSGeofencingZones zones = assertUnmarshalDoesNotThrow("v3_2_RC/geofencing_zones.json", GBFSGeofencingZones.class);
        GBFSFeature feature = zones.getData().getGeofencingZones().getFeatures().get(0);
        LngLatAlt coord = feature.getGeometry().getCoordinates().get(0).get(0).get(0);
        assertEquals(48.8322965864515, coord.getLatitude());
        assertEquals(2.27926295942083, coord.getLongitude());
    }
}
