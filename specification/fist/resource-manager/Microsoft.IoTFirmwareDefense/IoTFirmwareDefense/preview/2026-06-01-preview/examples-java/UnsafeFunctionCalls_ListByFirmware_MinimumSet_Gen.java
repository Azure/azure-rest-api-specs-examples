
/**
 * Samples for UnsafeFunctionCalls ListByFirmware.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01-preview/UnsafeFunctionCalls_ListByFirmware_MinimumSet_Gen.json
     */
    /**
     * Sample code: UnsafeFunctionCalls_ListByFirmware_MinimumSet_Gen.
     * 
     * @param manager Entry point to IoTFirmwareDefenseManager.
     */
    public static void unsafeFunctionCallsListByFirmwareMinimumSetGen(
        com.azure.resourcemanager.iotfirmwaredefense.IoTFirmwareDefenseManager manager) {
        manager.unsafeFunctionCalls().listByFirmware("FirmwareAnalysisRG", "default",
            "00000000-0000-0000-0000-000000000000", com.azure.core.util.Context.NONE);
    }
}
