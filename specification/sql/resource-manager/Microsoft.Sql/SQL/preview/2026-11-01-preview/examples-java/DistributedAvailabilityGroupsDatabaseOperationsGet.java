
/**
 * Samples for DistributedAvailabilityGroupsDatabaseOperations Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/DistributedAvailabilityGroupsDatabaseOperationsGet.json
     */
    /**
     * Sample code: Gets the database operation of the distributed availability group.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void getsTheDatabaseOperationOfTheDistributedAvailabilityGroup(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getDistributedAvailabilityGroupsDatabaseOperations().getWithResponse("testrg", "testcl",
            "dag", "7f3c2a1e-5b4d-4c8e-9a6f-0d1e2b3c4d5e", com.azure.core.util.Context.NONE);
    }
}
