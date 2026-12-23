
/**
 * Samples for NamespaceTopicEventSubscriptions ListByNamespaceTopic.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/NamespaceTopicEventSubscriptions_ListByNamespaceTopic.json
     */
    /**
     * Sample code: NamespaceTopicEventSubscriptions_ListByNamespaceTopic.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void namespaceTopicEventSubscriptionsListByNamespaceTopic(
        com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.namespaceTopicEventSubscriptions().listByNamespaceTopic("examplerg", "examplenamespace2",
            "examplenamespacetopic2", null, null, com.azure.core.util.Context.NONE);
    }
}
