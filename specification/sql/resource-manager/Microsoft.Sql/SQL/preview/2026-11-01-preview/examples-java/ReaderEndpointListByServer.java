
/**
 * Samples for ReaderEndpoints ListByServer.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ReaderEndpointListByServer.json
     */
    /**
     * Sample code: List reader endpoints by server.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void listReaderEndpointsByServer(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getReaderEndpoints().listByServer("Default", "reader-endpoint-server",
            com.azure.core.util.Context.NONE);
    }
}
