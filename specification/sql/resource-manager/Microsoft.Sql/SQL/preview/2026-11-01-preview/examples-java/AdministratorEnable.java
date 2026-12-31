
import com.azure.resourcemanager.sql.models.AdministratorName;

/**
 * Samples for ServerAzureADAdministrators Enable.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/AdministratorEnable.json
     */
    /**
     * Sample code: Enables the Azure Active Directory administrator on the server.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void
        enablesTheAzureActiveDirectoryAdministratorOnTheServer(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getServerAzureADAdministrators().enable("sqlcrudtest-4799", "sqlcrudtest-6440",
            AdministratorName.ACTIVE_DIRECTORY, com.azure.core.util.Context.NONE);
    }
}
