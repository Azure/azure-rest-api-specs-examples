
/**
 * Samples for StorageTransferFlows List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/listStorageTransferFlowsBySubscription.json
     */
    /**
     * Sample code: Lists the storage transfer flows in a subscription.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void listsTheStorageTransferFlowsInASubscription(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.storageTransferFlows().list(com.azure.core.util.Context.NONE);
    }
}
