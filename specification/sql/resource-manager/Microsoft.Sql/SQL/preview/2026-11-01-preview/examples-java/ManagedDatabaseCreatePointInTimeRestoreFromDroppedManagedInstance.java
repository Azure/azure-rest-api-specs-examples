
import com.azure.resourcemanager.sql.fluent.models.ManagedDatabaseInner;
import com.azure.resourcemanager.sql.models.ManagedDatabaseCreateMode;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for ManagedDatabases CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ManagedDatabaseCreatePointInTimeRestoreFromDroppedManagedInstance.json
     */
    /**
     * Sample code: Creates a new managed database using point in time restore from a dropped managed instance.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void createsANewManagedDatabaseUsingPointInTimeRestoreFromADroppedManagedInstance(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedDatabases().createOrUpdate("target-rg", "target-mi", "restored-database",
            new ManagedDatabaseInner().withLocation("eastus")
                .withRestorePointInTime(OffsetDateTime.parse("2026-08-01T12:20:00Z"))
                .withCreateMode(ManagedDatabaseCreateMode.POINT_IN_TIME_RESTORE).withRestorableDroppedDatabaseId(
                    "/subscriptions/00000000-1111-2222-3333-444444444444/providers/Microsoft.Sql/locations/eastus/restorableDroppedManagedInstances/dropped-mi,134300610000000000/restorableDroppedManagedDatabases/source-database,134300607000000000"),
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
