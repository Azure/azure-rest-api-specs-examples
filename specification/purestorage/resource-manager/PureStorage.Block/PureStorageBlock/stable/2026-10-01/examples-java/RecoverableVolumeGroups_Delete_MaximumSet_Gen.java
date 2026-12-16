
/**
 * Samples for RecoverableVolumeGroups Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/RecoverableVolumeGroups_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: RecoverableVolumeGroups_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        recoverableVolumeGroupsDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.recoverableVolumeGroups().delete("rgpurestorage", "storagepool-01", "volumegroup-01",
            com.azure.core.util.Context.NONE);
    }
}
