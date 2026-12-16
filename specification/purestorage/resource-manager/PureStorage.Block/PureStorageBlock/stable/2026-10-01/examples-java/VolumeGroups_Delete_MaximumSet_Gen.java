
/**
 * Samples for VolumeGroups Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroups_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroups_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void volumeGroupsDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroups().delete("rgpurestorage", "storagepool-01", "volumegroup-01",
            com.azure.core.util.Context.NONE);
    }
}
