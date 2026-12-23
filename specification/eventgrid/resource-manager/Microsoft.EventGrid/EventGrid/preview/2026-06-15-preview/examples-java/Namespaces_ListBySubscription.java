
/**
 * Samples for Namespaces List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Namespaces_ListBySubscription.json
     */
    /**
     * Sample code: Namespaces_ListBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void namespacesListBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.namespaces().list(null, null, com.azure.core.util.Context.NONE);
    }
}
