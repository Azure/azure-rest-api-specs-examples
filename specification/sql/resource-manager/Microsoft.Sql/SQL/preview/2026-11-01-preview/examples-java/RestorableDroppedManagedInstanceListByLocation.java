
/**
 * Samples for RestorableDroppedManagedInstancesByLocation ListByLocation.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/RestorableDroppedManagedInstanceListByLocation.json
     */
    /**
     * Sample code: Lists restorable dropped managed instances in a location.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        listsRestorableDroppedManagedInstancesInALocation(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getRestorableDroppedManagedInstancesByLocations().listByLocation("eastus",
            com.azure.core.util.Context.NONE);
    }
}
