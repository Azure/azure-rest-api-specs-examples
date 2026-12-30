
/**
 * Samples for ManagedInstanceLongTermRetentionBackups LockTimeBasedImmutability.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/LockTimeBasedImmutabilityManagedInstanceLongTermRetentionBackup.json
     */
    /**
     * Sample code: Lock time based immutability of the managed instance long term retention backup.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void lockTimeBasedImmutabilityOfTheManagedInstanceLongTermRetentionBackup(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedInstanceLongTermRetentionBackups().lockTimeBasedImmutability("japaneast",
            "testInstance", "testDatabase", "55555555-6666-7777-8888-999999999999;131637960820000000;Archive",
            com.azure.core.util.Context.NONE);
    }
}
