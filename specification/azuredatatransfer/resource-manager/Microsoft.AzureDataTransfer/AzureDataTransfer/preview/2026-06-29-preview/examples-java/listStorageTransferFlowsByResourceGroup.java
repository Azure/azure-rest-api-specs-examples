
/**
 * Samples for StorageTransferFlows ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-29-preview/listStorageTransferFlowsByResourceGroup.json
     */
    /**
     * Sample code: Lists the storage transfer flows in a resource group.
     * 
     * @param manager Entry point to DataTransferManager.
     */
    public static void listsTheStorageTransferFlowsInAResourceGroup(
        com.azure.resourcemanager.datatransfer.DataTransferManager manager) {
        manager.storageTransferFlows().listByResourceGroup("testRG", com.azure.core.util.Context.NONE);
    }
}
