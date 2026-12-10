
/**
 * Samples for Metadata List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/Metadata_List.json
     */
    /**
     * Sample code: GetMetadata.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void getMetadata(com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.metadatas().list(com.azure.core.util.Context.NONE);
    }
}
