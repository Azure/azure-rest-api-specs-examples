
/**
 * Samples for Volumes ListByVolumeGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Volumes_ListByVolumeGroup_MaximumSet_Gen.json
     */
    /**
     * Sample code: Volumes_ListByVolumeGroup.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        volumesListByVolumeGroup(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumes().listByVolumeGroup("rgpurestorage", "storagepool-01", "volumegroup-01",
            com.azure.core.util.Context.NONE);
    }
}
