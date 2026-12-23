
/**
 * Samples for TopicEventSubscriptions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/TopicEventSubscriptions_List.json
     */
    /**
     * Sample code: TopicEventSubscriptions_List.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void topicEventSubscriptionsList(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.topicEventSubscriptions().list("examplerg", "exampleTopic1", null, null,
            com.azure.core.util.Context.NONE);
    }
}
