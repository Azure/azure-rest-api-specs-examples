
/**
 * Samples for Partitions CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/Partitions_CreateOrUpdate.json
     */
    /**
     * Sample code: CreatePartition.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void createPartition(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.partitions().define("Partition1").withRegion("eastus").withExistingZkpRollup("testrg", "Jack").create();
    }
}
