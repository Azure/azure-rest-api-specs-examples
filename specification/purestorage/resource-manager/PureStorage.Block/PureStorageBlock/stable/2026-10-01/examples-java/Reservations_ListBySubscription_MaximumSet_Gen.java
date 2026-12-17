
/**
 * Samples for Reservations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Reservations_ListBySubscription_MaximumSet_Gen.json
     */
    /**
     * Sample code: Reservations_ListBySubscription.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        reservationsListBySubscription(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.reservations().list(com.azure.core.util.Context.NONE);
    }
}
