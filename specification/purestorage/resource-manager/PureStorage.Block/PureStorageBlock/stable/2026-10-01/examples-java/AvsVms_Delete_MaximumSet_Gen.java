
/**
 * Samples for AvsVms Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/AvsVms_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: AvsVms_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void avsVmsDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.avsVms().delete("rgpurestorage", "storagepool-01", "abc123def456", com.azure.core.util.Context.NONE);
    }
}
