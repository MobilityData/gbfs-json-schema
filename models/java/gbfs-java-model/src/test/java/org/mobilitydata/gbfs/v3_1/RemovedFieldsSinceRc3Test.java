package org.mobilitydata.gbfs.v3_1;

import com.fasterxml.jackson.annotation.JsonProperty;
import org.junit.jupiter.api.Test;
import org.mobilitydata.gbfs.v3_1.manifest.GBFSDataset;
import org.mobilitydata.gbfs.v3_1.station_information.GBFSStation;
import org.mobilitydata.gbfs.v3_1.system_pricing_plans.GBFSPlan;
import org.mobilitydata.gbfs.v3_1.vehicle_types.GBFSVehicleType;

import java.lang.reflect.Field;
import java.util.Arrays;
import java.util.List;
import java.util.Set;
import java.util.stream.Collectors;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * Fields that were in v3.1-RC3 and removed in the final v3.1 must not be in the model.
 * <p>
 * Deserializing cannot catch a leftover field: unknown properties end up in {@code additionalProperties}.
 */
class RemovedFieldsSinceRc3Test {

    @Test
    void vehicleTypeHasNoMinAge() {
        assertThat(jsonProperties(GBFSVehicleType.class)).doesNotContain("min_age");
    }

    @Test
    void stationHasNoCity() {
        assertThat(jsonProperties(GBFSStation.class)).doesNotContain("city");
    }

    @Test
    void planHasNoFareCappingOrReservationPrices() {
        assertThat(jsonProperties(GBFSPlan.class))
                .doesNotContainAnyElementsOf(List.of("fare_capping", "reservation_price_per_min", "reservation_price_flat_rate"));
    }

    @Test
    void datasetHasNoAreaOrCountryCode() {
        assertThat(jsonProperties(GBFSDataset.class)).doesNotContainAnyElementsOf(List.of("area", "country_code"));
    }

    @Test
    void jsonPropertiesSeesDeclaredFields() {
        // Guards the checks above against passing because the lookup itself is broken
        assertThat(jsonProperties(GBFSVehicleType.class)).contains("vehicle_type_id", "form_factor");
    }

    private static Set<String> jsonProperties(Class<?> type) {
        return Arrays.stream(type.getDeclaredFields())
                .map(field -> field.getAnnotation(JsonProperty.class))
                .filter(annotation -> annotation != null)
                .map(JsonProperty::value)
                .collect(Collectors.toSet());
    }
}
