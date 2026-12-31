
/**
 * Samples for DistributedAvailabilityGroupsDatabaseOperations ListByDistributedAvailabilityGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/DistributedAvailabilityGroupsDatabaseOperationsList.json
     */
    /**
     * Sample code: Lists all database operations for the distributed availability group.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void listsAllDatabaseOperationsForTheDistributedAvailabilityGroup(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getDistributedAvailabilityGroupsDatabaseOperations()
            .listByDistributedAvailabilityGroup("testrg", "testcl", "dag", null, com.azure.core.util.Context.NONE);
    }
}
