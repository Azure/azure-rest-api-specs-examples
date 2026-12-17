
/**
 * Samples for Reservations GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Reservations_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: Reservations_Get.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void reservationsGet(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.reservations().getByResourceGroupWithResponse("rgpurestorage", "storagepool-01",
            com.azure.core.util.Context.NONE);
    }
}
