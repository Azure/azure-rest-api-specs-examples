
/**
 * Samples for RecoverableVolumeGroups ListByStoragePool.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/RecoverableVolumeGroups_ListByStoragePool_MaximumSet_Gen.json
     */
    /**
     * Sample code: RecoverableVolumeGroups_ListByStoragePool.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void recoverableVolumeGroupsListByStoragePool(
        com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.recoverableVolumeGroups().listByStoragePool("rgpurestorage", "storagepool-01",
            com.azure.core.util.Context.NONE);
    }
}
