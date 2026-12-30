
import com.azure.resourcemanager.sql.models.ServerProtectionSettingsName;

/**
 * Samples for ServerProtectionSettingsOperation Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/GetServerProtectionSettings.json
     */
    /**
     * Sample code: Get logical server protection settings after opt-in has completed.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void getLogicalServerProtectionSettingsAfterOptInHasCompleted(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getServerProtectionSettingsOperations().getWithResponse("protection-rg",
            "protection-server", ServerProtectionSettingsName.DEFAULT, com.azure.core.util.Context.NONE);
    }
}
