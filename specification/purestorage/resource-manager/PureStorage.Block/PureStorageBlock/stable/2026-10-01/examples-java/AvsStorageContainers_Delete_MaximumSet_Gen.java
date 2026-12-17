
/**
 * Samples for AvsStorageContainers Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/AvsStorageContainers_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: AvsStorageContainers_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        avsStorageContainersDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.avsStorageContainers().delete("rgpurestorage", "storagepool-01", "container-01",
            com.azure.core.util.Context.NONE);
    }
}
