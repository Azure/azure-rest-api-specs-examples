
import com.azure.resourcemanager.sql.fluent.models.ManagedDatabaseInner;
import com.azure.resourcemanager.sql.models.ManagedDatabaseCreateMode;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ManagedDatabases CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ManagedDatabaseCreateRestoreLtrBackup.json
     */
    /**
     * Sample code: Creates a new managed database from restoring a long term retention backup.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void createsANewManagedDatabaseFromRestoringALongTermRetentionBackup(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedDatabases()
            .createOrUpdate("Default-SQL-EastAsia", "managedInstance", "managedDatabase", new ManagedDatabaseInner()
                .withLocation("EastAsia").withCreateMode(ManagedDatabaseCreateMode.RESTORE_LONG_TERM_RETENTION_BACKUP)
                .withLongTermRetentionBackupResourceId(
                    "/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default-SQL-EastAsia/providers/Microsoft.Sql/locations/EastAsia/longTermRetentionManagedInstances/managedInstance/longTermRetentionDatabases/managedDatabase/longTermRetentionManagedInstanceBackups/66349b17-1afa-47af-af39-82d2118bbab8;134269634640000000;Hot"),
                com.azure.core.util.Context.NONE);
    }

    // Use "Map.of" if available
    @SuppressWarnings("unchecked")
    private static <T> Map<String, T> mapOf(Object... inputs) {
        Map<String, T> map = new HashMap<>();
        for (int i = 0; i < inputs.length; i += 2) {
            String key = (String) inputs[i];
            T value = (T) inputs[i + 1];
            map.put(key, value);
        }
        return map;
    }
}
