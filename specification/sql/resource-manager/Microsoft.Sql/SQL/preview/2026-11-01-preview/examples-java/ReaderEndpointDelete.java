
/**
 * Samples for ReaderEndpoints Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ReaderEndpointDelete.json
     */
    /**
     * Sample code: Delete reader endpoint.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void deleteReaderEndpoint(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getReaderEndpoints().delete("Default", "reader-endpoint-server",
            "reader-endpoint-test-1", com.azure.core.util.Context.NONE);
    }
}
