
/**
 * Samples for AvsStorageContainers Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/AvsStorageContainers_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: AvsStorageContainers_Get.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        avsStorageContainersGet(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.avsStorageContainers().getWithResponse("rgpurestorage", "storagepool-01", "container-01",
            com.azure.core.util.Context.NONE);
    }
}
