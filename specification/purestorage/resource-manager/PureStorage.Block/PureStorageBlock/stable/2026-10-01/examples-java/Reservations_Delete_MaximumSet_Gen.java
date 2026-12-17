
/**
 * Samples for Reservations Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/Reservations_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: Reservations_Delete.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void reservationsDelete(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.reservations().delete("rgpurestorage", "storagepool-01", com.azure.core.util.Context.NONE);
    }
}
