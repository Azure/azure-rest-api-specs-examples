
/**
 * Samples for ManagedInstanceLongTermRetentionBackups RemoveLegalHoldImmutability.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/RemoveLegalHoldImmutabilityManagedInstanceLongTermRetentionBackup.json
     */
    /**
     * Sample code: Remove legal hold immutability of the managed instance long term retention backup.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void removeLegalHoldImmutabilityOfTheManagedInstanceLongTermRetentionBackup(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedInstanceLongTermRetentionBackups().removeLegalHoldImmutability("japaneast",
            "testInstance", "testDatabase", "55555555-6666-7777-8888-999999999999;131637960820000000;Archive",
            com.azure.core.util.Context.NONE);
    }
}
