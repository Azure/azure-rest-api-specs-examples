
/**
 * Samples for AvsStorageContainerVolumes Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/AvsStorageContainerVolumes_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: AvsStorageContainerVolumes_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        avsStorageContainerVolumesDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.avsStorageContainerVolumes().delete("rgpurestorage", "storagepool-01", "container-01", "a1b2c3d4-e5f6",
            com.azure.core.util.Context.NONE);
    }
}
