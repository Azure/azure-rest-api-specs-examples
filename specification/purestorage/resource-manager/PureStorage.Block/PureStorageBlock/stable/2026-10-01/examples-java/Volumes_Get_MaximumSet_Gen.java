
/**
 * Samples for Volumes Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Volumes_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: Volumes_Get.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void volumesGet(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumes().getWithResponse("rgpurestorage", "storagepool-01", "volumegroup-01", "volume-01",
            com.azure.core.util.Context.NONE);
    }
}
