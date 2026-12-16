
/**
 * Samples for StoragePools GetHealthStatus.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/StoragePools_GetHealthStatus_MaximumSet_Gen.json
     */
    /**
     * Sample code: StoragePools_GetHealthStatus.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        storagePoolsGetHealthStatus(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.storagePools().getHealthStatusWithResponse("rgpurestorage", "storagepool-01",
            com.azure.core.util.Context.NONE);
    }
}
