
/**
 * Samples for RestorableDroppedManagedInstancesByLocation Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/RestorableDroppedManagedInstanceGetByLocation.json
     */
    /**
     * Sample code: Gets a restorable dropped managed instance in a location.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        getsARestorableDroppedManagedInstanceInALocation(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getRestorableDroppedManagedInstancesByLocations().getWithResponse("eastus",
            "dropped-mi,134300610000000000", com.azure.core.util.Context.NONE);
    }
}
