
/**
 * Samples for DomainTopicEventSubscriptions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/DomainTopicEventSubscriptions_List.json
     */
    /**
     * Sample code: DomainTopicEventSubscriptions_List.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainTopicEventSubscriptionsList(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domainTopicEventSubscriptions().list("examplerg", "exampleDomain1", "exampleDomainTopic1", null, null,
            com.azure.core.util.Context.NONE);
    }
}
