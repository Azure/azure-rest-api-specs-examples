
/**
 * Samples for TopicEventSubscriptions Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/TopicEventSubscriptions_Get.json
     */
    /**
     * Sample code: TopicEventSubscriptions_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void topicEventSubscriptionsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.topicEventSubscriptions().getWithResponse("examplerg", "exampleTopic1", "examplesubscription1",
            com.azure.core.util.Context.NONE);
    }
}
