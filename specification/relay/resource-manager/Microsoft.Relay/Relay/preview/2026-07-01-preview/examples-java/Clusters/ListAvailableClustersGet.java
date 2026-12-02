
/**
 * Samples for Clusters ListAvailableClusterRegion.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01-preview/Clusters/ListAvailableClustersGet.json
     */
    /**
     * Sample code: ListAvailableClusters.
     * 
     * @param manager Entry point to RelayManager.
     */
    public static void listAvailableClusters(com.azure.resourcemanager.relay.RelayManager manager) {
        manager.clusters().listAvailableClusterRegionWithResponse(com.azure.core.util.Context.NONE);
    }
}
