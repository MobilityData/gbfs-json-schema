package org.mobilitydata.gbfs.v3_2_RC;

import org.geojson.LngLatAlt;
import org.geojson.MultiPolygon;
import org.junit.jupiter.api.Test;
import org.mobilitydata.gbfs.TestBase;
import org.mobilitydata.gbfs.v3_2_RC.manifest.GBFSDataset;
import org.mobilitydata.gbfs.v3_2_RC.manifest.GBFSManifest;
import org.mobilitydata.gbfs.v3_2_RC.station_information.GBFSStationInformation;
import org.mobilitydata.gbfs.v3_2_RC.system_pricing_plans.GBFSPlan;
import org.mobilitydata.gbfs.v3_2_RC.system_pricing_plans.GBFSSystemPricingPlans;
import org.mobilitydata.gbfs.v3_2_RC.vehicle_types.GBFSVehicleTypes;

import java.util.List;

import static org.assertj.core.api.Assertions.assertThat;

/**
 * Fields added in v3.2-RC on top of v3.1 are read from the test resources with their expected types.
 */
class NewFieldsSinceV31Test extends TestBase {

    @Test
    void manifestDatasetHasAreaAndCountryCode() {
        GBFSDataset dataset = assertUnmarshalDoesNotThrow("v3_2_RC/manifest.json", GBFSManifest.class)
                .getData().getDatasets().get(0);
        MultiPolygon area = dataset.getArea();
        LngLatAlt first = area.getCoordinates().get(0).get(0).get(0);
        assertThat(first.getLongitude()).isEqualTo(13.10821);
        assertThat(first.getLatitude()).isEqualTo(52.58563);
        assertThat(dataset.getCountryCode()).isEqualTo("DE");
    }

    @Test
    void vehicleTypeHasMinAge() {
        Integer minAge = assertUnmarshalDoesNotThrow("v3_2_RC/vehicle_types.json", GBFSVehicleTypes.class)
                .getData().getVehicleTypes().get(0).getMinAge();
        assertThat(minAge).isEqualTo(14);
    }

    @Test
    void stationHasCity() {
        String city = assertUnmarshalDoesNotThrow("v3_2_RC/station_information.json", GBFSStationInformation.class)
                .getData().getStations().get(0).getCity();
        assertThat(city).isEqualTo("Paris");
    }

    @Test
    void planHasReservationPricesFareCappingAndMaxRentalDuration() {
        List<GBFSPlan> plans = assertUnmarshalDoesNotThrow("v3_2_RC/system_pricing_plans.json", GBFSSystemPricingPlans.class)
                .getData().getPlans();
        GBFSPlan perMin = plans.get(0);
        GBFSPlan flatRate = plans.get(1);
        Double reservationPricePerMin = perMin.getReservationPricePerMin();
        Double reservationPriceFlatRate = flatRate.getReservationPriceFlatRate();
        Integer maxRentalDuration = flatRate.getMaxRentalDuration();
        Integer cappingDuration = flatRate.getFareCapping().getDuration();
        Double cappingPrice = flatRate.getFareCapping().getPrice();

        assertThat(reservationPricePerMin).isEqualTo(0.15);
        assertThat(perMin.getReservationPriceFlatRate()).isNull();
        assertThat(reservationPriceFlatRate).isEqualTo(1.0);
        assertThat(flatRate.getReservationPricePerMin()).isNull();
        assertThat(maxRentalDuration).isEqualTo(120);
        assertThat(cappingDuration).isEqualTo(1440);
        assertThat(cappingPrice).isEqualTo(20.0);
    }
}
