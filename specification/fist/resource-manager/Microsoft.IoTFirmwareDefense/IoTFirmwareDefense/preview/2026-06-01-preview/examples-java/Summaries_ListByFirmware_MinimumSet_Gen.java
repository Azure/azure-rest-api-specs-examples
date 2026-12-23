
/**
 * Samples for Summaries ListByFirmware.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01-preview/Summaries_ListByFirmware_MinimumSet_Gen.json
     */
    /**
     * Sample code: Summaries_ListByFirmware_MinimumSet_Gen.
     * 
     * @param manager Entry point to IoTFirmwareDefenseManager.
     */
    public static void summariesListByFirmwareMinimumSetGen(
        com.azure.resourcemanager.iotfirmwaredefense.IoTFirmwareDefenseManager manager) {
        manager.summaries().listByFirmware("FirmwareAnalysisRG", "default", "00000000-0000-0000-0000-000000000000",
            com.azure.core.util.Context.NONE);
    }
}
