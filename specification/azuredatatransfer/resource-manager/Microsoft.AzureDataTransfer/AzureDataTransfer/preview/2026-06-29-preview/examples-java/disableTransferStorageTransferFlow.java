
/**
 * Samples for StorageTransferFlows DisableTransfer.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/disableTransferStorageTransferFlow.json
     */
    /**
     * Sample code: Stops data transfer through the storage transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void stopsDataTransferThroughTheStorageTransferFlow(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.storageTransferFlows().disableTransfer("testRG", "testStorageTransferFlow",
            com.azure.core.util.Context.NONE);
    }
}
