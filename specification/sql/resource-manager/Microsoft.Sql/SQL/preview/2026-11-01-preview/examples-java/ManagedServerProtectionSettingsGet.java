
import com.azure.resourcemanager.sql.models.ServerProtectionSettingsName;

/**
 * Samples for ManagedInstanceServerProtectionSettingsOperation Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ManagedServerProtectionSettingsGet.json
     */
    /**
     * Sample code: Get managed instance server protection settings.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        getManagedInstanceServerProtectionSettings(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getManagedInstanceServerProtectionSettingsOperations().getWithResponse("rg", "testsvr",
            ServerProtectionSettingsName.DEFAULT, com.azure.core.util.Context.NONE);
    }
}
