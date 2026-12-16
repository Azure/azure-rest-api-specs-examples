
/**
 * Samples for CapacitySettings Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/DeleteCapacitySettings.json
     */
    /**
     * Sample code: Delete Capacity Settings.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void deleteCapacitySettings(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.capacitySettings().delete("test-rg", "myCluster", "default", com.azure.core.util.Context.NONE);
    }
}
