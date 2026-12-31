
/**
 * Samples for ServerProtectionSettingsOperation ListByServer.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ListServerProtectionSettings.json
     */
    /**
     * Sample code: List the logical server's singleton protection settings after opt-in.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void listTheLogicalServerSSingletonProtectionSettingsAfterOptIn(
        com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getServerProtectionSettingsOperations().listByServer("protection-rg",
            "protection-server", com.azure.core.util.Context.NONE);
    }
}
