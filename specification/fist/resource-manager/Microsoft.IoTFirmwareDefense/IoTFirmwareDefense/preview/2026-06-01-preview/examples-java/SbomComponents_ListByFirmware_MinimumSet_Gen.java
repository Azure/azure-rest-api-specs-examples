
/**
 * Samples for SbomComponents ListByFirmware.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01-preview/SbomComponents_ListByFirmware_MinimumSet_Gen.json
     */
    /**
     * Sample code: SbomComponents_ListByFirmware_MinimumSet_Gen.
     * 
     * @param manager Entry point to IoTFirmwareDefenseManager.
     */
    public static void sbomComponentsListByFirmwareMinimumSetGen(
        com.azure.resourcemanager.iotfirmwaredefense.IoTFirmwareDefenseManager manager) {
        manager.sbomComponents().listByFirmware("FirmwareAnalysisRG", "default", "00000000-0000-0000-0000-000000000000",
            com.azure.core.util.Context.NONE);
    }
}
