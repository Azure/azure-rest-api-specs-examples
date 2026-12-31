
/**
 * Samples for ReaderEndpoints Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01-preview/ReaderEndpointGet.json
     */
    /**
     * Sample code: Get reader endpoint.
     * 
     * @param manager Entry point to SqlServerManager.
     */
    public static void getReaderEndpoint(com.azure.resourcemanager.sql.SqlServerManager manager) {
        manager.serviceClient().getReaderEndpoints().getWithResponse("Default", "reader-endpoint-server",
            "reader-endpoint-test-1", com.azure.core.util.Context.NONE);
    }
}
