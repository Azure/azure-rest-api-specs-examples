
/**
 * Samples for Clusters ListSkus.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01-preview/Clusters/ClusterSkusGet.json
     */
    /**
     * Sample code: ClusterSkusGet.
     * 
     * @param manager Entry point to RelayManager.
     */
    public static void clusterSkusGet(com.azure.resourcemanager.relay.RelayManager manager) {
        manager.clusters().listSkusWithResponse("myResourceGroup", "testCluster", com.azure.core.util.Context.NONE);
    }
}
