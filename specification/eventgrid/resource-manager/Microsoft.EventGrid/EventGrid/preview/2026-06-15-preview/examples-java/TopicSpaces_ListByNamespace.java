
/**
 * Samples for TopicSpaces ListByNamespace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/TopicSpaces_ListByNamespace.json
     */
    /**
     * Sample code: TopicSpaces_ListByNamespace.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void topicSpacesListByNamespace(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.topicSpaces().listByNamespace("examplerg", "namespace123", null, null,
            com.azure.core.util.Context.NONE);
    }
}
