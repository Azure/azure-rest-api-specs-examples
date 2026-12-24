
/**
 * Samples for DomainTopicEventSubscriptions Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/DomainTopicEventSubscriptions_Get.json
     */
    /**
     * Sample code: DomainTopicEventSubscriptions_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainTopicEventSubscriptionsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domainTopicEventSubscriptions().getWithResponse("examplerg", "exampleDomain1", "exampleDomainTopic1",
            "examplesubscription1", com.azure.core.util.Context.NONE);
    }
}
