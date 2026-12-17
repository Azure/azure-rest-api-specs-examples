
/**
 * Samples for AvsVms Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/AvsVms_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: AvsVms_Get.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void avsVmsGet(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.avsVms().getWithResponse("rgpurestorage", "storagepool-01", "abc123def456",
            com.azure.core.util.Context.NONE);
    }
}
