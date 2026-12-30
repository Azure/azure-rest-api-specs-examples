
import com.azure.resourcemanager.sql.models.ManagedShortTermRetentionPolicyName;

/**
 * Samples for ManagedDatabaseFromDroppedManagedInstanceBackupShortTermRetentionPolicies Get.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-11-01-preview/GetManagedShortTermRetentionPolicyRestorableDroppedFromDroppedManagedInstance.json
     */
    /**
     * Sample code: Gets the short-term retention policy for a database under a dropped managed instance.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void getsTheShortTermRetentionPolicyForADatabaseUnderADroppedManagedInstance(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedDatabaseFromDroppedManagedInstanceBackupShortTermRetentionPolicies()
            .getWithResponse("eastus", "dropped-mi,134300610000000000", "source-database,134300607000000000",
                ManagedShortTermRetentionPolicyName.DEFAULT, com.azure.core.util.Context.NONE);
    }
}
