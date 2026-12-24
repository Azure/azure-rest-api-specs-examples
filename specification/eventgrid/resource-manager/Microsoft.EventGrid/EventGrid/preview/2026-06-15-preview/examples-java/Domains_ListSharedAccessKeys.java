
/**
 * Samples for Domains ListSharedAccessKeys.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Domains_ListSharedAccessKeys.json
     */
    /**
     * Sample code: Domains_ListSharedAccessKeys.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainsListSharedAccessKeys(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domains().listSharedAccessKeysWithResponse("examplerg", "exampledomain2",
            com.azure.core.util.Context.NONE);
    }
}
