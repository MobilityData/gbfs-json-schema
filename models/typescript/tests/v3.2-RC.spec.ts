import { createCheckers, TIface } from "ts-interface-checker";
import type { v32rc } from "../index";

// checker model
import GbfsVersionsTI from '../v3.2-RC/test-type-checkers/gbfs_versions-ti';
import GbfsTI from '../v3.2-RC/test-type-checkers/gbfs-ti';
import GeofencingZonesTI from '../v3.2-RC/test-type-checkers/geofencing_zones-ti';
import ManifestTI from '../v3.2-RC/test-type-checkers/manifest-ti';
import StationsInformationTI from '../v3.2-RC/test-type-checkers/station_information-ti';
import StationStatusTI from '../v3.2-RC/test-type-checkers/station_status-ti';
import SystemAlertsTI from "../v3.2-RC/test-type-checkers/system_alerts-ti";
import SystemInformationTI from '../v3.2-RC/test-type-checkers/system_information-ti';
import SystemPricingPlansTI from '../v3.2-RC/test-type-checkers/system_pricing_plans-ti'
import SystemRegionsTI  from "../v3.2-RC/test-type-checkers/system_regions-ti";
import VehicleAvailabilityTI from "../v3.2-RC/test-type-checkers/vehicle_availability-ti";
import VehicleStatusTI from "../v3.2-RC/test-type-checkers/vehicle_status-ti";
import VehicleTypesTI from '../v3.2-RC/test-type-checkers/vehicle_types-ti';

// checkers
const { GbfsVersions } = createCheckers(GbfsVersionsTI);
const { Gbfs } = createCheckers(GbfsTI);
const { GeofencingZones } = createCheckers(GeofencingZonesTI);
const { Manifest } = createCheckers(ManifestTI);
const { StationInformation } = createCheckers(StationsInformationTI);
const { StationStatus } = createCheckers(StationStatusTI);
const { SystemAlerts } = createCheckers(SystemAlertsTI);
const { SystemInformation } = createCheckers(SystemInformationTI);
const { SystemPricingPlans } = createCheckers(SystemPricingPlansTI);
const { SystemRegions } = createCheckers(SystemRegionsTI);
const { VehicleAvailability } = createCheckers(VehicleAvailabilityTI);
const { VehicleStatus } = createCheckers(VehicleStatusTI);
const { VehicleTypes } = createCheckers(VehicleTypesTI);

// json test data: these are gbfs with no errors for v3.2-RC
import gbfsVersionsJson from '../../../testFixtures/v3.2-RC/gbfs_versions.json';
import gbfsJson from '../../../testFixtures/v3.2-RC/gbfs.json';
import geofencingZonesJson from '../../../testFixtures/v3.2-RC/geofencing_zones.json';
import manifestJson from '../../../testFixtures/v3.2-RC/manifest.json';
import stationInformationJson from '../../../testFixtures/v3.2-RC/station_information.json';
import stationStatusJson from '../../../testFixtures/v3.2-RC/station_status.json';
import systemAlertsJson from '../../../testFixtures/v3.2-RC/system_alerts.json';
import systemInformationJson from '../../../testFixtures/v3.2-RC/system_information.json';
import systemPricingPlansJson from '../../../testFixtures/v3.2-RC/system_pricing_plans.json';
import systemRegionsJson from '../../../testFixtures/v3.2-RC/system_regions.json';
import vehicleAvailabilityJson from '../../../testFixtures/v3.2-RC/vehicle_availability.json';
import vehicleStatusJson from '../../../testFixtures/v3.2-RC/vehicle_status.json';
import vehicleTypesJson from '../../../testFixtures/v3.2-RC/vehicle_types.json';

// Date objects cannot be represented in JSON
// Manual checks for dates are required
describe('GBFS Validator v3.2-RC', () => {
    it('should check if gbfs_versions is valid', () => {
        expect(() => {
            GbfsVersions.strictCheck(gbfsVersionsJson);
        }).not.toThrow();
    });

    it('should check if gbfs is valid', () => {
        expect(() => {
            Gbfs.strictCheck(gbfsJson);
        }).not.toThrow();
    });

    it('should check if geofencing_zones is valid', () => {
        expect(() => {
            GeofencingZones.strictCheck(geofencingZonesJson);
        }).not.toThrow();
    });

    it('should check if manifest is valid', () => {
        expect(() => {
            Manifest.strictCheck(manifestJson);
        }).not.toThrow();
    });

    it('should check if station_information is valid', () => {
        expect(() => {
            StationInformation.strictCheck(stationInformationJson);
        }).not.toThrow();
    });

    it('should check if station_status is valid', () => {
        expect(() => {
            StationStatus.strictCheck(stationStatusJson);
        }).not.toThrow();
    });

    it('should check if system_alerts is valid', () => {
        expect(() => {
            SystemAlerts.strictCheck(systemAlertsJson);
        }).not.toThrow();
     });

    it('should check if system_information is valid', () => {
        expect(() => {
            SystemInformation.strictCheck(systemInformationJson);
        }).not.toThrow();
    });

    it('should check if system_pricing_plans is valid', () => { 
        expect(() => {
            SystemPricingPlans.strictCheck(systemPricingPlansJson);
        }).not.toThrow();
    });

    it('should check if system_regions is valid', () => { 
        expect(() => {
            SystemRegions.strictCheck(systemRegionsJson);
        }).not.toThrow();
    });
    it('should check if vehicle_availability is valid', () => {
        expect(() => {
            VehicleAvailability.strictCheck(vehicleAvailabilityJson);
        }).not.toThrow();
    });

    it('should check if vehicle_status is valid', () => {
        expect(() => {
            VehicleStatus.strictCheck(vehicleStatusJson);
        }).not.toThrow();
    });

    it('should check if vehicle_types is valid', () => {
        expect(() => {
            VehicleTypes.strictCheck(vehicleTypesJson);
        }).not.toThrow();
    });
    // Fields added in v3.2-RC on top of v3.1 must be declared in the types.
    // The generated interfaces accept unknown keys, so this checks the declared properties.
    describe('fields added since v3.1', () => {
        const propNames = (iface: any): string[] => (iface as TIface).props.map((p) => p.name);

        it.each([
            ['vehicle_types VehicleType', VehicleTypesTI.VehicleType, ['min_age']],
            ['station_information Station', StationsInformationTI.Station, ['city']],
            ['system_pricing_plans Plan', SystemPricingPlansTI.Plan, ['fare_capping', 'max_rental_duration', 'reservation_price_per_min', 'reservation_price_flat_rate']],
            ['manifest Dataset', ManifestTI.Dataset, ['area', 'country_code']],
        ])('%s declares added fields', (_name, iface, added) => {
            expect(propNames(iface)).toEqual(expect.arrayContaining(added as string[]));
        });
    });

    it('should expose v3.2-RC from the root index as v32rc', () => {
        // Fails to compile if the alias is missing, or resolves to `any` (for example a wrong path)
        type IsAny<T> = 0 extends 1 & T ? true : false;
        const aliasIsTyped: IsAny<v32rc.Gbfs> extends true ? never : true = true;
        const gbfs: v32rc.Gbfs = gbfsJson as unknown as v32rc.Gbfs;
        expect(aliasIsTyped).toBe(true);
        expect(gbfs.version).toBe('3.2-RC');
    });
});