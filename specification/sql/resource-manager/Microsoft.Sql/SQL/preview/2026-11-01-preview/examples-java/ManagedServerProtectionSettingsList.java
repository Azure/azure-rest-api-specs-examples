
/**
 * Samples for ManagedInstanceServerProtectionSettingsOperation ListByManagedInstance.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ManagedServerProtectionSettingsList.json
     */
    /**
     * Sample code: List managed instance server protection settings.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        listManagedInstanceServerProtectionSettings(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedInstanceServerProtectionSettingsOperations().listByManagedInstance("rg",
            "testsvr", com.azure.core.util.Context.NONE);
    }
}
