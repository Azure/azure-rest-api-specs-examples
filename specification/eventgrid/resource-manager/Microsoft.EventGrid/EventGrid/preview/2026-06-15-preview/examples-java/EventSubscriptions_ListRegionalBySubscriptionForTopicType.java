
/**
 * Samples for EventSubscriptions ListRegionalBySubscriptionForTopicType.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/EventSubscriptions_ListRegionalBySubscriptionForTopicType.json
     */
    /**
     * Sample code: EventSubscriptions_ListRegionalBySubscriptionForTopicType.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void eventSubscriptionsListRegionalBySubscriptionForTopicType(
        com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.eventSubscriptions().listRegionalBySubscriptionForTopicType("westus2", "Microsoft.EventHub.namespaces",
            null, null, com.azure.core.util.Context.NONE);
    }
}
