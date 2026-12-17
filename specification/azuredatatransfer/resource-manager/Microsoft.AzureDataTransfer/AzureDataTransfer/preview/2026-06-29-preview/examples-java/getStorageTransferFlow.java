
/**
 * Samples for StorageTransferFlows GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/getStorageTransferFlow.json
     */
    /**
     * Sample code: Gets the storage transfer flow.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void getsTheStorageTransferFlow(com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.storageTransferFlows().getByResourceGroupWithResponse("testRG", "testStorageTransferFlow",
            com.azure.core.util.Context.NONE);
    }
}
