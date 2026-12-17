
/**
 * Samples for Reservations ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Reservations_ListByResourceGroup_MaximumSet_Gen.json
     */
    /**
     * Sample code: Reservations_ListByResourceGroup.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        reservationsListByResourceGroup(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.reservations().listByResourceGroup("rgpurestorage", com.azure.core.util.Context.NONE);
    }
}
