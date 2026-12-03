
/**
 * Samples for Partitions Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/Partitions_Get.json
     */
    /**
     * Sample code: GetPartition.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void getPartition(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.partitions().getWithResponse("testrg", "Jack", "Partition1", com.azure.core.util.Context.NONE);
    }
}
