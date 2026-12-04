
/**
 * Samples for Partitions Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/Partitions_Delete.json
     */
    /**
     * Sample code: DeletePartition.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void deletePartition(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.partitions().delete("testrg", "Jack", "Partition1", com.azure.core.util.Context.NONE);
    }
}
