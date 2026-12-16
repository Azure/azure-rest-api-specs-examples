
/**
 * Samples for VolumeGroupSnapshots Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroupSnapshots_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroupSnapshots_Get.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        volumeGroupSnapshotsGet(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroupSnapshots().getWithResponse("rgpurestorage", "storagepool-01", "volumegroup-01", "01",
            com.azure.core.util.Context.NONE);
    }
}
