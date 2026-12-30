
/**
 * Samples for ReaderEndpointsList ListByDatabase.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ReaderEndpointListByDatabase.json
     */
    /**
     * Sample code: List reader endpoints.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void listReaderEndpoints(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getReaderEndpointsLists().listByDatabase("Default", "primary-server",
            "primary-database", com.azure.core.util.Context.NONE);
    }
}
