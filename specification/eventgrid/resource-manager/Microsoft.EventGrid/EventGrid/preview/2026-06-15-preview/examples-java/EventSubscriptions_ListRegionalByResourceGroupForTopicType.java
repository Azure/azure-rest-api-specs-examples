
/**
 * Samples for EventSubscriptions ListRegionalByResourceGroupForTopicType.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/EventSubscriptions_ListRegionalByResourceGroupForTopicType.json
     */
    /**
     * Sample code: EventSubscriptions_ListRegionalByResourceGroupForTopicType.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void eventSubscriptionsListRegionalByResourceGroupForTopicType(
        com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.eventSubscriptions().listRegionalByResourceGroupForTopicType("examplerg", "westus2",
            "Microsoft.EventHub.namespaces", null, null, com.azure.core.util.Context.NONE);
    }
}
