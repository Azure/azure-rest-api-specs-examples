
/**
 * Samples for Clusters List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01-preview/Clusters/ClustersListBySubscription.json
     */
    /**
     * Sample code: ClustersListBySubscription.
     * 
     * @param manager Entry point to RelayManager.
     */
    public static void clustersListBySubscription(com.azure.resourcemanager.relay.RelayManager manager) {
        manager.clusters().list(com.azure.core.util.Context.NONE);
    }
}
