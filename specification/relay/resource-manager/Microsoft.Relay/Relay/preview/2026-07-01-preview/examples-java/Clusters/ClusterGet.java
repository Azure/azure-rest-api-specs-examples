
/**
 * Samples for Clusters GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01-preview/Clusters/ClusterGet.json
     */
    /**
     * Sample code: ClusterGet.
     * 
     * @param manager Entry point to RelayManager.
     */
    public static void clusterGet(com.azure.resourcemanager.relay.RelayManager manager) {
        manager.clusters().getByResourceGroupWithResponse("myResourceGroup", "testCluster",
            com.azure.core.util.Context.NONE);
    }
}
