
/**
 * Samples for StorageTransferFlows Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/deleteStorageTransferFlow.json
     */
    /**
     * Sample code: Deletes the storage transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void
        deletesTheStorageTransferFlow(com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.storageTransferFlows().delete("testRG", "testStorageTransferFlow", com.azure.core.util.Context.NONE);
    }
}
