
/**
 * Samples for Topics List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Topics_ListBySubscription.json
     */
    /**
     * Sample code: Topics_ListBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void topicsListBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.topics().list(null, null, com.azure.core.util.Context.NONE);
    }
}
