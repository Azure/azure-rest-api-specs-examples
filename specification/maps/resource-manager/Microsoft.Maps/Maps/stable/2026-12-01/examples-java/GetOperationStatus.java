
/**
 * Samples for OperationStatus Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/GetOperationStatus.json
     */
    /**
     * Sample code: OperationStatus_Get.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void operationStatusGet(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.operationStatus().getWithResponse("eastus", "01234567-89ab-4def-0123-456789abcdef",
            com.azure.core.util.Context.NONE);
    }
}
