
/**
 * Samples for EventSubscriptions ListGlobalBySubscriptionForTopicType.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/EventSubscriptions_ListGlobalBySubscriptionForTopicType.json
     */
    /**
     * Sample code: EventSubscriptions_ListGlobalBySubscriptionForTopicType.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void eventSubscriptionsListGlobalBySubscriptionForTopicType(
        com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.eventSubscriptions().listGlobalBySubscriptionForTopicType("Microsoft.Resources.Subscriptions", null,
            null, com.azure.core.util.Context.NONE);
    }
}
