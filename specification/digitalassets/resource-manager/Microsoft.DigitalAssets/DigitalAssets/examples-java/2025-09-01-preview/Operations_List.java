
/**
 * Samples for Operations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/Operations_List.json
     */
    /**
     * Sample code: ListOperations.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void listOperations(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.operations().list(com.azure.core.util.Context.NONE);
    }
}
