
/**
 * Samples for ZkpRollups ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/ZkpRollups_ListByResourceGroup.json
     */
    /**
     * Sample code: ListZkpRollupsByResourceGroup.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void
        listZkpRollupsByResourceGroup(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.zkpRollups().listByResourceGroup("testrg", com.azure.core.util.Context.NONE);
    }
}
