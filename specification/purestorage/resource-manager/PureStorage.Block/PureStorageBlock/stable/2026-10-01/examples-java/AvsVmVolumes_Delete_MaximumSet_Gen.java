
/**
 * Samples for AvsVmVolumes Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/AvsVmVolumes_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: AvsVmVolumes_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void avsVmVolumesDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.avsVmVolumes().delete("rgpurestorage", "storagepool-01", "abc123def456", "a1b2c3d4-e5f6",
            com.azure.core.util.Context.NONE);
    }
}
