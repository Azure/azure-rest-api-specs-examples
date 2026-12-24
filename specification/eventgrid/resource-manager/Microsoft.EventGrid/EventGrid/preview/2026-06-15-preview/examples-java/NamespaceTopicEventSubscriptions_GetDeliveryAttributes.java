
/**
 * Samples for NamespaceTopicEventSubscriptions GetDeliveryAttributes.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/NamespaceTopicEventSubscriptions_GetDeliveryAttributes.json
     */
    /**
     * Sample code: NamespaceTopicEventSubscriptions_GetDeliveryAttributes.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void namespaceTopicEventSubscriptionsGetDeliveryAttributes(
        com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.namespaceTopicEventSubscriptions().getDeliveryAttributesWithResponse("examplerg", "exampleNamespace",
            "exampleNamespaceTopic", "exampleEventSubscriptionName", com.azure.core.util.Context.NONE);
    }
}
