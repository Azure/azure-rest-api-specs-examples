
/**
 * Samples for VolumeGroupSnapshots Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroupSnapshots_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroupSnapshots_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        volumeGroupSnapshotsDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroupSnapshots().delete("rgpurestorage", "storagepool-01", "volumegroup-01", "snapshotdd",
            com.azure.core.util.Context.NONE);
    }
}
