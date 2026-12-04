
/**
 * Samples for ZkpRollups List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/ZkpRollups_ListBySubscription.json
     */
    /**
     * Sample code: ListZkpRollupsBySubscription.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void
        listZkpRollupsBySubscription(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.zkpRollups().list(com.azure.core.util.Context.NONE);
    }
}
