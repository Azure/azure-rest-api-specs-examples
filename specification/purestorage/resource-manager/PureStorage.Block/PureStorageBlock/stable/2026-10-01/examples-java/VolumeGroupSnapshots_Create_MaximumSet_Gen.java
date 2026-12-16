
import com.azure.resourcemanager.purestorageblock.models.VolumeGroupSnapshotProperties;

/**
 * Samples for VolumeGroupSnapshots Create.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroupSnapshots_Create_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroupSnapshots_Create.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        volumeGroupSnapshotsCreate(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroupSnapshots().define("snapshot-01")
            .withExistingVolumeGroup("rgpurestorage", "storagepool-01", "volumegroup-01")
            .withProperties(new VolumeGroupSnapshotProperties().withSourceSnapshotResourceId(
                "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/rgpurestorage/providers/PureStorage.Block/storagePools/storagepool-01/volumeGroups/volumegroup-01/snapshots/snapshot-01"))
            .create();
    }
}
