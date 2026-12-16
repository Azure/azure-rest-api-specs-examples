
/**
 * Samples for CapacitySettings Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/GetCapacitySettings.json
     */
    /**
     * Sample code: Get CapacitySettings.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void getCapacitySettings(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.capacitySettings().getWithResponse("test-rg", "myCluster", "default", com.azure.core.util.Context.NONE);
    }
}
