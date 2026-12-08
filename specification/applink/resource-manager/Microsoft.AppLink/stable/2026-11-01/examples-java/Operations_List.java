
/**
 * Samples for Operations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-01/Operations_List.json
     */
    /**
     * Sample code: Operations_List.
     * 
     * @param manager Entry point to AppnetworkManager.
     */
    public static void operationsList(com.azure.resourcemanager.appnetwork.AppnetworkManager manager) {
        manager.operations().list(com.azure.core.util.Context.NONE);
    }
}
