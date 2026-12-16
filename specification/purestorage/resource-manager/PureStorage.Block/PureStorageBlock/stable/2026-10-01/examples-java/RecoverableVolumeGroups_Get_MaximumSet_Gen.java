
/**
 * Samples for RecoverableVolumeGroups Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/RecoverableVolumeGroups_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: RecoverableVolumeGroups_Get.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        recoverableVolumeGroupsGet(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.recoverableVolumeGroups().getWithResponse("rgpurestorage", "storagepool-01", "volumegroup-01",
            com.azure.core.util.Context.NONE);
    }
}
