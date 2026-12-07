package org.mobilitydata.gbfs.v3_2_RC;

import org.junit.jupiter.api.Test;
import org.mobilitydata.gbfs.JsonEquivalence;
import org.mobilitydata.gbfs.v3_2_RC.gbfs.GBFSGbfs;
import org.mobilitydata.gbfs.v3_2_RC.gbfs_versions.GBFSGbfsVersions;
import org.mobilitydata.gbfs.v3_2_RC.geofencing_zones.GBFSGeofencingZones;
import org.mobilitydata.gbfs.v3_2_RC.manifest.GBFSManifest;
import org.mobilitydata.gbfs.v3_2_RC.station_information.GBFSStationInformation;
import org.mobilitydata.gbfs.v3_2_RC.station_status.GBFSStationStatus;
import org.mobilitydata.gbfs.v3_2_RC.system_alerts.GBFSSystemAlerts;
import org.mobilitydata.gbfs.v3_2_RC.system_information.GBFSSystemInformation;
import org.mobilitydata.gbfs.v3_2_RC.system_pricing_plans.GBFSSystemPricingPlans;
import org.mobilitydata.gbfs.v3_2_RC.system_regions.GBFSSystemRegions;
import org.mobilitydata.gbfs.v3_2_RC.vehicle_availability.GBFSVehicleAvailability;
import org.mobilitydata.gbfs.v3_2_RC.vehicle_status.GBFSVehicleStatus;
import org.mobilitydata.gbfs.v3_2_RC.vehicle_types.GBFSVehicleTypes;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;

import java.io.IOException;
import java.io.InputStream;
import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.Collection;
import java.util.Collections;
import java.util.IdentityHashMap;
import java.util.List;
import java.util.Set;
import java.util.LinkedHashMap;
import java.util.Map;

import static org.assertj.core.api.Assertions.assertThat;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Serializing a deserialized feed must give back the same JSON, see {@link JsonEquivalence} for what counts as the same.
 */
class RoundTripTest {
    private static final ObjectMapper MAPPER = new ObjectMapper();

    private static final Map<String, Class<?>> FEEDS = new LinkedHashMap<>();

    static {
        FEEDS.put("gbfs", GBFSGbfs.class);
        FEEDS.put("gbfs_versions", GBFSGbfsVersions.class);
        FEEDS.put("geofencing_zones", GBFSGeofencingZones.class);
        FEEDS.put("manifest", GBFSManifest.class);
        FEEDS.put("station_information", GBFSStationInformation.class);
        FEEDS.put("station_status", GBFSStationStatus.class);
        FEEDS.put("system_alerts", GBFSSystemAlerts.class);
        FEEDS.put("system_information", GBFSSystemInformation.class);
        FEEDS.put("system_pricing_plans", GBFSSystemPricingPlans.class);
        FEEDS.put("system_regions", GBFSSystemRegions.class);
        FEEDS.put("vehicle_availability", GBFSVehicleAvailability.class);
        FEEDS.put("vehicle_status", GBFSVehicleStatus.class);
        FEEDS.put("vehicle_types", GBFSVehicleTypes.class);
    }

    @Test
    void v32RcFeedsRoundTrip() throws IOException {
        for (Map.Entry<String, Class<?>> feed : FEEDS.entrySet()) {
            String path = "v3_2_RC/" + feed.getKey() + ".json";
            JsonNode original;
            Object model;
            try (InputStream in = getClass().getClassLoader().getResourceAsStream(path)) {
                byte[] bytes = in.readAllBytes();
                original = MAPPER.readTree(bytes);
                model = MAPPER.readValue(bytes, feed.getValue());
            }
            JsonNode written = MAPPER.valueToTree(model);
            assertTrue(JsonEquivalence.equivalent(original, written), path + "\nexpected: " + original + "\nwas: " + written);
        }
    }
    /**
     * Every field in the test resources must map to a model property. A field the model does not declare (a typo, or
     * one removed from the spec) lands in {@code additionalProperties} and the round trip above still passes.
     */
    @Test
    void v32RcFeedsHaveNoUnmodeledFields() throws Exception {
        for (Map.Entry<String, Class<?>> feed : FEEDS.entrySet()) {
            String path = "v3_2_RC/" + feed.getKey() + ".json";
            Object model;
            try (InputStream in = getClass().getClassLoader().getResourceAsStream(path)) {
                model = MAPPER.readValue(in, feed.getValue());
            }
            List<String> unmodeled = new ArrayList<>();
            collectAdditionalProperties(model, "", unmodeled, Collections.newSetFromMap(new IdentityHashMap<>()));
            assertThat(unmodeled).as(path).isEmpty();
        }
    }

    private static void collectAdditionalProperties(Object value, String path, List<String> out, Set<Object> seen) throws Exception {
        if (value == null || !seen.add(value)) {
            return;
        }
        if (value instanceof Collection<?> items) {
            int i = 0;
            for (Object item : items) {
                collectAdditionalProperties(item, path + "[" + i++ + "]", out, seen);
            }
            return;
        }
        if (!value.getClass().getPackageName().startsWith("org.mobilitydata.gbfs")) {
            return;
        }
        for (Method getter : value.getClass().getMethods()) {
            if (getter.getParameterCount() != 0 || !getter.getName().startsWith("get") || getter.getName().equals("getClass")) {
                continue;
            }
            Object property = getter.invoke(value);
            if (getter.getName().equals("getAdditionalProperties")) {
                if (property instanceof Map<?, ?> extra && !extra.isEmpty()) {
                    out.add(path + extra.keySet());
                }
            } else {
                collectAdditionalProperties(property, path + "." + getter.getName().substring(3), out, seen);
            }
        }
    }
}
