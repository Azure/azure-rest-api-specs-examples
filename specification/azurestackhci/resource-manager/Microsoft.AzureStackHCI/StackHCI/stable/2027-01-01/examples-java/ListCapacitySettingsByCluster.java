
/**
 * Samples for CapacitySettings ListByClusters.
 */
public final class Main {
    /*
     * x-ms-original-file: 2027-01-01/ListCapacitySettingsByCluster.json
     */
    /**
     * Sample code: List Capacity Settings by Cluster.
     * 
     * @param manager Entry point to AzureStackHciManager.
     */
    public static void
        listCapacitySettingsByCluster(com.azure.resourcemanager.azurestackhci.AzureStackHciManager manager) {
        manager.capacitySettings().listByClusters("test-rg", "myCluster", com.azure.core.util.Context.NONE);
    }
}
