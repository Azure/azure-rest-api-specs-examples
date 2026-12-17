
/**
 * Samples for StorageTransferFlows EnableTransfer.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/enableTransferStorageTransferFlow.json
     */
    /**
     * Sample code: Starts data transfer through the storage transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void startsDataTransferThroughTheStorageTransferFlow(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.storageTransferFlows().enableTransfer("testRG", "testStorageTransferFlow",
            com.azure.core.util.Context.NONE);
    }
}
