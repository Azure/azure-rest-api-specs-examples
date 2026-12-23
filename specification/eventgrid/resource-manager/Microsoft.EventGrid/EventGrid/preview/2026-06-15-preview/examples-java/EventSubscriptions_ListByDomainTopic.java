
/**
 * Samples for EventSubscriptions ListByDomainTopic.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/EventSubscriptions_ListByDomainTopic.json
     */
    /**
     * Sample code: EventSubscriptions_ListByDomainTopic.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void
        eventSubscriptionsListByDomainTopic(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.eventSubscriptions().listByDomainTopic("examplerg", "domain1", "topic1", null, null,
            com.azure.core.util.Context.NONE);
    }
}
