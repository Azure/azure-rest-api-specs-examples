
/**
 * Samples for VolumeGroups GetStatus.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroups_GetStatus_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroups_GetStatus.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        volumeGroupsGetStatus(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroups().getStatusWithResponse("rgpurestorage", "storagepool-01", "volumegroup-01",
            com.azure.core.util.Context.NONE);
    }
}
