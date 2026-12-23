
/**
 * Samples for SystemTopicEventSubscriptions GetDeliveryAttributes.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/SystemTopicEventSubscriptions_GetDeliveryAttributes.json
     */
    /**
     * Sample code: SystemTopicEventSubscriptions_GetDeliveryAttributes.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void systemTopicEventSubscriptionsGetDeliveryAttributes(
        com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.systemTopicEventSubscriptions().getDeliveryAttributesWithResponse("examplerg", "exampleSystemTopic1",
            "examplesubscription1", com.azure.core.util.Context.NONE);
    }
}
