
/**
 * Samples for Partitions ListByParent.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/Partitions_ListByParent.json
     */
    /**
     * Sample code: ListPartitionsByParent.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void listPartitionsByParent(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.partitions().listByParent("testrg", "Jack", com.azure.core.util.Context.NONE);
    }
}
