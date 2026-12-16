
/**
 * Samples for VolumeGroupSnapshots ListByVolumeGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroupSnapshots_ListByVolumeGroup_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroupSnapshots_ListByVolumeGroup.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void volumeGroupSnapshotsListByVolumeGroup(
        com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroupSnapshots().listByVolumeGroup("rgpurestorage", "storagepool-01", "volumegroup-01", null,
            null, null, null, com.azure.core.util.Context.NONE);
    }
}
