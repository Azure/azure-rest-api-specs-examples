
/**
 * Samples for RestorableDroppedManagedDatabasesFromDroppedManagedInstance ListByDroppedManagedInstance.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/RestorableDroppedManagedDatabaseListFromDroppedManagedInstance.json
     */
    /**
     * Sample code: Lists restorable databases under a dropped managed instance.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        listsRestorableDatabasesUnderADroppedManagedInstance(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getRestorableDroppedManagedDatabasesFromDroppedManagedInstances()
            .listByDroppedManagedInstance("eastus", "dropped-mi,134300610000000000", com.azure.core.util.Context.NONE);
    }
}
