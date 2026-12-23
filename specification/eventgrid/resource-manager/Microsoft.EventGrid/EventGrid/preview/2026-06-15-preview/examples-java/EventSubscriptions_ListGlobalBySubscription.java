
/**
 * Samples for EventSubscriptions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/EventSubscriptions_ListGlobalBySubscription.json
     */
    /**
     * Sample code: EventSubscriptions_ListGlobalBySubscription.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void
        eventSubscriptionsListGlobalBySubscription(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.eventSubscriptions().list(null, null, com.azure.core.util.Context.NONE);
    }
}
