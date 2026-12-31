
/**
 * Samples for ManagedDatabaseFromDroppedManagedInstanceBackupShortTermRetentionPolicies
 * ListByRestorableDroppedManagedDatabase.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-11-01-preview/GetListManagedShortTermRetentionPolicyRestorableDroppedFromDroppedManagedInstance.json
     */
    /**
     * Sample code: Lists short-term retention policies for a database under a dropped managed instance.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void listsShortTermRetentionPoliciesForADatabaseUnderADroppedManagedInstance(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedDatabaseFromDroppedManagedInstanceBackupShortTermRetentionPolicies()
            .listByRestorableDroppedManagedDatabase("eastus", "dropped-mi,134300610000000000",
                "source-database,134300607000000000", com.azure.core.util.Context.NONE);
    }
}
