
/**
 * Samples for Reservations LatestLinkedSaaS.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Reservations_LatestLinkedSaaS_MaximumSet_Gen.json
     */
    /**
     * Sample code: Reservations_LatestLinkedSaaS.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        reservationsLatestLinkedSaaS(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.reservations().latestLinkedSaaSWithResponse("rgpurestorage", "reservation-01",
            com.azure.core.util.Context.NONE);
    }
}
