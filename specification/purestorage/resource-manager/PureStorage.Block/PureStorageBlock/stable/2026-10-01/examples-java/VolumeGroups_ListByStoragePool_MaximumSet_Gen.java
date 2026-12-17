
/**
 * Samples for VolumeGroups ListByStoragePool.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroups_ListByStoragePool_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroups_ListByStoragePool.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        volumeGroupsListByStoragePool(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroups().listByStoragePool("rgpurestorage", "storagepool-01", com.azure.core.util.Context.NONE);
    }
}
